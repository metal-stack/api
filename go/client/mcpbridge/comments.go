package mcpbridge

import (
	_ "embed"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// api.binpb is a buf image of all protos *with* source info, written by
// `make -C proto image`. protoc-gen-go strips comments from the descriptors in
// the .pb.go files, so this image is the only runtime source for them.
//
//go:embed api.binpb
var apiImage []byte

// comments maps full names of methods, messages and fields to their leading comment.
var comments = sync.OnceValue(func() map[string]string {
	out, _ := commentsFromImage(apiImage)
	return out
})

// commentsFromImage returns the leading comments of all methods, messages and
// fields in a buf image, keyed by full name (e.g. "metalstack.api.v2.IPService.Get").
func commentsFromImage(image []byte) (map[string]string, error) {
	var fds descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(image, &fds); err != nil {
		return nil, err
	}
	files, err := protodesc.NewFiles(&fds)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		locs := fd.SourceLocations()
		add := func(d protoreflect.Descriptor) {
			if c := strings.TrimSpace(locs.ByDescriptor(d).LeadingComments); c != "" {
				out[string(d.FullName())] = c
			}
		}
		var walkMsg func(md protoreflect.MessageDescriptor)
		walkMsg = func(md protoreflect.MessageDescriptor) {
			add(md)
			for i := 0; i < md.Fields().Len(); i++ {
				add(md.Fields().Get(i))
			}
			for i := 0; i < md.Messages().Len(); i++ {
				walkMsg(md.Messages().Get(i))
			}
		}
		for i := 0; i < fd.Messages().Len(); i++ {
			walkMsg(fd.Messages().Get(i))
		}
		for i := 0; i < fd.Services().Len(); i++ {
			ms := fd.Services().Get(i).Methods()
			for j := 0; j < ms.Len(); j++ {
				add(ms.Get(j))
			}
		}
		return true
	})
	return out, nil
}
