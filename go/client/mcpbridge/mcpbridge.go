// Package mcpbridge exposes the unary RPCs of any connect-go (v1 simple mode or v2)
// client as MCP tools, at runtime, using protobuf reflection. No code generation.
//
// Depends only on:
//   - google.golang.org/protobuf (protoreflect, protoregistry, protojson)
//   - github.com/modelcontextprotocol/go-sdk/mcp
//
// The connect client is called through Go reflection, so this file does not
// import connect at all and survives connect-go major versions.
package mcpbridge

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Options controls which RPCs become tools and how they are described.
type Options struct {
	// Prefix replaces the default "<pkg>_<version>_<service>" part of tool names,
	// e.g. "users" -> "users_get". Leave empty when registering several services.
	Prefix string
	// Include filters methods; nil means all unary methods.
	Include func(protoreflect.MethodDescriptor) bool
	// Descriptions maps full method names ("pkg.v1.UserService.GetUser") to the
	// tool description shown to the model. Fill it by hand, or with
	// CommentsFromImage (see comments.go) to reuse your proto comments.
	Descriptions map[string]string
	// MaxDepth limits schema recursion for nested/recursive messages (default 5).
	MaxDepth int
}

var (
	ctxType = reflect.TypeFor[context.Context]()
	errType = reflect.TypeFor[error]()
	msgType = reflect.TypeFor[proto.Message]()
)

// Register adds one MCP tool per unary RPC of the named service.
//
//	client := userv1connect.NewUserServiceClient(httpClient, baseURL, ...)
//	err := mcpbridge.Register(server, "acme.user.v1.UserService", client, mcpbridge.Options{Prefix: "users"})
//
// The client's methods must look like  func(context.Context, *Req) (*Res, error),
// which is what connect-go v2 generates (bare messages, no connect.Request wrapper).
func Register(s *mcp.Server, serviceName protoreflect.FullName, client any, opt Options) error {
	if opt.MaxDepth == 0 {
		opt.MaxDepth = 5
	}
	d, err := protoregistry.GlobalFiles.FindDescriptorByName(serviceName)
	if err != nil {
		return fmt.Errorf("mcpbridge: service %s not registered (import its .pb.go package): %w", serviceName, err)
	}
	svc, ok := d.(protoreflect.ServiceDescriptor)
	if !ok {
		return fmt.Errorf("mcpbridge: %s is not a service", serviceName)
	}

	cv := reflect.ValueOf(client)
	methods := svc.Methods()
	for i := 0; i < methods.Len(); i++ {
		md := methods.Get(i)
		if md.IsStreamingClient() || md.IsStreamingServer() {
			continue // MCP tools are request/response only
		}
		if opt.Include != nil && !opt.Include(md) {
			continue
		}

		fn := cv.MethodByName(string(md.Name()))
		if !fn.IsValid() {
			return fmt.Errorf("mcpbridge: client %T has no method %s", client, md.Name())
		}
		if err := checkSignature(fn.Type()); err != nil {
			return fmt.Errorf("mcpbridge: %s: %w", md.FullName(), err)
		}
		inType, err := protoregistry.GlobalTypes.FindMessageByName(md.Input().FullName())
		if err != nil {
			return fmt.Errorf("mcpbridge: %s: %w", md.Input().FullName(), err)
		}

		desc := opt.Descriptions[string(md.FullName())]
		if desc == "" {
			desc = comments()[string(md.FullName())]
		}
		if desc == "" {
			desc = fmt.Sprintf("Calls the %s RPC.", md.FullName())
		}
		readOnly := isReadOnly(md)
		ann := &mcp.ToolAnnotations{ReadOnlyHint: readOnly, IdempotentHint: readOnly || isIdempotent(md)}

		s.AddTool(&mcp.Tool{
			Name:        toolName(opt.Prefix, md),
			Description: desc,
			InputSchema: messageSchema(md.Input(), 0, opt.MaxDepth),
			Annotations: ann,
		}, handler(fn, inType))
	}
	return nil
}

func checkSignature(t reflect.Type) error {
	if t.NumIn() != 2 || t.NumOut() != 2 ||
		!t.In(0).Implements(ctxType) || !t.In(1).Implements(msgType) ||
		!t.Out(0).Implements(msgType) || !t.Out(1).Implements(errType) {
		return fmt.Errorf("want func(context.Context, *Req) (*Res, error), got %s "+
			"(connect-go v1 clients use connect.Request; enable simple mode or wrap the client)", t)
	}
	return nil
}

func handler(fn reflect.Value, inType protoreflect.MessageType) mcp.ToolHandler {
	unmarshal := protojson.UnmarshalOptions{} // reject unknown fields so the model gets feedback
	marshal := protojson.MarshalOptions{UseProtoNames: false, EmitUnpopulated: false}

	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		in := inType.New().Interface()
		if args := req.Params.Arguments; len(args) > 0 && string(args) != "null" {
			if err := unmarshal.Unmarshal(args, in); err != nil {
				return errResult("invalid arguments: " + err.Error()), nil
			}
		}

		out := fn.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(in)})
		if e, _ := out[1].Interface().(error); e != nil {
			if errors.Is(e, context.Canceled) {
				return nil, e
			}
			// connect errors format as "code: message", which is useful to the model.
			return errResult(e.Error()), nil
		}

		res, _ := out[0].Interface().(proto.Message)
		if res == nil {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "{}"}}}, nil
		}
		b, err := marshal.Marshal(res)
		if err != nil {
			return errResult("encoding response: " + err.Error()), nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil
	}
}

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

func isReadOnly(md protoreflect.MethodDescriptor) bool {
	o, _ := md.Options().(*descriptorpb.MethodOptions)
	return o.GetIdempotencyLevel() == descriptorpb.MethodOptions_NO_SIDE_EFFECTS
}

func isIdempotent(md protoreflect.MethodDescriptor) bool {
	o, _ := md.Options().(*descriptorpb.MethodOptions)
	return o.GetIdempotencyLevel() == descriptorpb.MethodOptions_IDEMPOTENT
}

// toolName builds a name that is unique across all services and packages,
// e.g. metalstack.api.v2.IPService.Get -> "api_v2_ip_get" and
// metalstack.admin.v2.IPService.Get -> "admin_v2_ip_get".
// Only [a-z0-9_] is used, since several clients reject dots in tool names.
// If Prefix is set it replaces the package+service part: "<prefix>_get".
func toolName(prefix string, md protoreflect.MethodDescriptor) string {
	if prefix == "" {
		svc := md.Parent().(protoreflect.ServiceDescriptor)
		pkg := strings.Split(string(svc.ParentFile().Package()), ".")
		if len(pkg) > 2 {
			pkg = pkg[len(pkg)-2:] // "metalstack.api.v2" -> api, v2
		}
		prefix = strings.Join(pkg, "_") + "_" + snake(strings.TrimSuffix(string(svc.Name()), "Service"))
	}
	name := prefix + "_" + snake(string(md.Name()))
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}

// snake converts CamelCase to snake_case and keeps acronyms together:
// "SizeImageConstraint" -> "size_image_constraint", "IP" -> "ip", "BMCCommand" -> "bmc_command".
func snake(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, r := range rs {
		if unicode.IsUpper(r) && i > 0 {
			prevLower := unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1])
			acronymEnd := unicode.IsUpper(rs[i-1]) && i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if prevLower || acronymEnd {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// ---- JSON Schema from message descriptors (matches protojson encoding) ----

func messageSchema(md protoreflect.MessageDescriptor, depth, max int) map[string]any {
	if s, ok := wellKnown(md); ok {
		return s
	}
	if depth >= max {
		return map[string]any{"type": "object", "description": "nested " + string(md.FullName())}
	}
	props := map[string]any{}
	fields := md.Fields()
	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)
		s := fieldSchema(f, depth, max)
		desc := comments()[string(f.FullName())]
		if oo := f.ContainingOneof(); oo != nil && !oo.IsSynthetic() {
			desc = strings.TrimSpace(desc + fmt.Sprintf("\n(part of oneof %q: set at most one of its fields)", oo.Name()))
		}
		if desc != "" {
			s["description"] = desc
		}
		props[f.JSONName()] = s
	}
	return map[string]any{"type": "object", "properties": props}
}

func fieldSchema(f protoreflect.FieldDescriptor, depth, max int) map[string]any {
	if f.IsMap() {
		return map[string]any{"type": "object", "additionalProperties": singular(f.MapValue(), depth, max)}
	}
	s := singular(f, depth, max)
	if f.IsList() {
		return map[string]any{"type": "array", "items": s}
	}
	return s
}

func singular(f protoreflect.FieldDescriptor, depth, max int) map[string]any {
	switch f.Kind() {
	case protoreflect.BoolKind:
		return typ("boolean")
	case protoreflect.StringKind:
		return typ("string")
	case protoreflect.BytesKind:
		return map[string]any{"type": "string", "contentEncoding": "base64"}
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return typ("number")
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		// protojson emits 64-bit ints as strings but accepts both.
		return map[string]any{"type": []string{"integer", "string"}}
	case protoreflect.EnumKind:
		vals := f.Enum().Values()
		names := make([]string, 0, vals.Len())
		for i := 0; i < vals.Len(); i++ {
			names = append(names, string(vals.Get(i).Name()))
		}
		return map[string]any{"type": "string", "enum": names}
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return messageSchema(f.Message(), depth+1, max)
	default: // 32-bit integer kinds
		return typ("integer")
	}
}

func wellKnown(md protoreflect.MessageDescriptor) (map[string]any, bool) {
	switch md.FullName() {
	case "google.protobuf.Timestamp":
		return map[string]any{"type": "string", "format": "date-time"}, true
	case "google.protobuf.Duration":
		return map[string]any{"type": "string", "description": `duration like "1.5s"`}, true
	case "google.protobuf.FieldMask":
		return map[string]any{"type": "string", "description": "comma-separated camelCase field paths"}, true
	case "google.protobuf.Struct":
		return typ("object"), true
	case "google.protobuf.ListValue":
		return typ("array"), true
	case "google.protobuf.Value", "google.protobuf.Any":
		return map[string]any{}, true
	case "google.protobuf.Empty":
		return map[string]any{"type": "object", "properties": map[string]any{}}, true
	case "google.protobuf.StringValue":
		return typ("string"), true
	case "google.protobuf.BytesValue":
		return map[string]any{"type": "string", "contentEncoding": "base64"}, true
	case "google.protobuf.BoolValue":
		return typ("boolean"), true
	case "google.protobuf.FloatValue", "google.protobuf.DoubleValue":
		return typ("number"), true
	case "google.protobuf.Int32Value", "google.protobuf.UInt32Value":
		return typ("integer"), true
	case "google.protobuf.Int64Value", "google.protobuf.UInt64Value":
		return map[string]any{"type": []string{"integer", "string"}}, true
	}
	return nil, false
}

func typ(t string) map[string]any { return map[string]any{"type": t} }
