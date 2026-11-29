// Code generated generate_clients.go. DO NOT EDIT.
package client

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	compress "github.com/klauspost/connect-compress/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/metal-stack/api/go/client/mcpbridge"
	"github.com/metal-stack/api/go/metalstack/admin/v2/adminv2connect"
	"github.com/metal-stack/api/go/metalstack/api/v2/apiv2connect"
	"github.com/metal-stack/api/go/metalstack/infra/v2/infrav2connect"
)

type (
	Client interface {
		Adminv2() Adminv2
		Apiv2() Apiv2
		Infrav2() Infrav2

		Ping(context.Context, *PingConfig)
	}
	client struct {
		config *DialConfig

		interceptors []connect.Interceptor
	}
	Adminv2 interface {
		Audit() adminv2connect.AuditServiceClient
		Component() adminv2connect.ComponentServiceClient
		Filesystem() adminv2connect.FilesystemServiceClient
		Housekeeping() adminv2connect.HousekeepingServiceClient
		Image() adminv2connect.ImageServiceClient
		IP() adminv2connect.IPServiceClient
		Machine() adminv2connect.MachineServiceClient
		Network() adminv2connect.NetworkServiceClient
		Partition() adminv2connect.PartitionServiceClient
		Project() adminv2connect.ProjectServiceClient
		Size() adminv2connect.SizeServiceClient
		SizeImageConstraint() adminv2connect.SizeImageConstraintServiceClient
		SizeReservation() adminv2connect.SizeReservationServiceClient
		Switch() adminv2connect.SwitchServiceClient
		Task() adminv2connect.TaskServiceClient
		Tenant() adminv2connect.TenantServiceClient
		Token() adminv2connect.TokenServiceClient
		VPN() adminv2connect.VPNServiceClient

		EnableMCP(mcps *mcp.Server) error
	}

	adminv2 struct {
		auditservice               adminv2connect.AuditServiceClient
		componentservice           adminv2connect.ComponentServiceClient
		filesystemservice          adminv2connect.FilesystemServiceClient
		housekeepingservice        adminv2connect.HousekeepingServiceClient
		imageservice               adminv2connect.ImageServiceClient
		ipservice                  adminv2connect.IPServiceClient
		machineservice             adminv2connect.MachineServiceClient
		networkservice             adminv2connect.NetworkServiceClient
		partitionservice           adminv2connect.PartitionServiceClient
		projectservice             adminv2connect.ProjectServiceClient
		sizeservice                adminv2connect.SizeServiceClient
		sizeimageconstraintservice adminv2connect.SizeImageConstraintServiceClient
		sizereservationservice     adminv2connect.SizeReservationServiceClient
		switchservice              adminv2connect.SwitchServiceClient
		taskservice                adminv2connect.TaskServiceClient
		tenantservice              adminv2connect.TenantServiceClient
		tokenservice               adminv2connect.TokenServiceClient
		vpnservice                 adminv2connect.VPNServiceClient
	}

	Apiv2 interface {
		Audit() apiv2connect.AuditServiceClient
		Filesystem() apiv2connect.FilesystemServiceClient
		Health() apiv2connect.HealthServiceClient
		Image() apiv2connect.ImageServiceClient
		IP() apiv2connect.IPServiceClient
		Machine() apiv2connect.MachineServiceClient
		Method() apiv2connect.MethodServiceClient
		Network() apiv2connect.NetworkServiceClient
		Partition() apiv2connect.PartitionServiceClient
		Project() apiv2connect.ProjectServiceClient
		ProjectMember() apiv2connect.ProjectMemberServiceClient
		Size() apiv2connect.SizeServiceClient
		SizeImageConstraint() apiv2connect.SizeImageConstraintServiceClient
		SizeReservation() apiv2connect.SizeReservationServiceClient
		Tenant() apiv2connect.TenantServiceClient
		TenantMember() apiv2connect.TenantMemberServiceClient
		Token() apiv2connect.TokenServiceClient
		User() apiv2connect.UserServiceClient
		Version() apiv2connect.VersionServiceClient

		EnableMCP(mcps *mcp.Server) error
	}

	apiv2 struct {
		auditservice               apiv2connect.AuditServiceClient
		filesystemservice          apiv2connect.FilesystemServiceClient
		healthservice              apiv2connect.HealthServiceClient
		imageservice               apiv2connect.ImageServiceClient
		ipservice                  apiv2connect.IPServiceClient
		machineservice             apiv2connect.MachineServiceClient
		methodservice              apiv2connect.MethodServiceClient
		networkservice             apiv2connect.NetworkServiceClient
		partitionservice           apiv2connect.PartitionServiceClient
		projectservice             apiv2connect.ProjectServiceClient
		projectmemberservice       apiv2connect.ProjectMemberServiceClient
		sizeservice                apiv2connect.SizeServiceClient
		sizeimageconstraintservice apiv2connect.SizeImageConstraintServiceClient
		sizereservationservice     apiv2connect.SizeReservationServiceClient
		tenantservice              apiv2connect.TenantServiceClient
		tenantmemberservice        apiv2connect.TenantMemberServiceClient
		tokenservice               apiv2connect.TokenServiceClient
		userservice                apiv2connect.UserServiceClient
		versionservice             apiv2connect.VersionServiceClient
	}

	Infrav2 interface {
		BMC() infrav2connect.BMCServiceClient
		Boot() infrav2connect.BootServiceClient
		Component() infrav2connect.ComponentServiceClient
		Event() infrav2connect.EventServiceClient
		Switch() infrav2connect.SwitchServiceClient

		EnableMCP(mcps *mcp.Server) error
	}

	infrav2 struct {
		bmcservice       infrav2connect.BMCServiceClient
		bootservice      infrav2connect.BootServiceClient
		componentservice infrav2connect.ComponentServiceClient
		eventservice     infrav2connect.EventServiceClient
		switchservice    infrav2connect.SwitchServiceClient
	}
)

func (c *client) Adminv2() Adminv2 {
	a := &adminv2{
		auditservice: adminv2connect.NewAuditServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		componentservice: adminv2connect.NewComponentServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		filesystemservice: adminv2connect.NewFilesystemServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		housekeepingservice: adminv2connect.NewHousekeepingServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		imageservice: adminv2connect.NewImageServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		ipservice: adminv2connect.NewIPServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		machineservice: adminv2connect.NewMachineServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		networkservice: adminv2connect.NewNetworkServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		partitionservice: adminv2connect.NewPartitionServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		projectservice: adminv2connect.NewProjectServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizeservice: adminv2connect.NewSizeServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizeimageconstraintservice: adminv2connect.NewSizeImageConstraintServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizereservationservice: adminv2connect.NewSizeReservationServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		switchservice: adminv2connect.NewSwitchServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		taskservice: adminv2connect.NewTaskServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tenantservice: adminv2connect.NewTenantServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tokenservice: adminv2connect.NewTokenServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		vpnservice: adminv2connect.NewVPNServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *adminv2) Audit() adminv2connect.AuditServiceClient {
	return c.auditservice
}
func (c *adminv2) Component() adminv2connect.ComponentServiceClient {
	return c.componentservice
}
func (c *adminv2) Filesystem() adminv2connect.FilesystemServiceClient {
	return c.filesystemservice
}
func (c *adminv2) Housekeeping() adminv2connect.HousekeepingServiceClient {
	return c.housekeepingservice
}
func (c *adminv2) Image() adminv2connect.ImageServiceClient {
	return c.imageservice
}
func (c *adminv2) IP() adminv2connect.IPServiceClient {
	return c.ipservice
}
func (c *adminv2) Machine() adminv2connect.MachineServiceClient {
	return c.machineservice
}
func (c *adminv2) Network() adminv2connect.NetworkServiceClient {
	return c.networkservice
}
func (c *adminv2) Partition() adminv2connect.PartitionServiceClient {
	return c.partitionservice
}
func (c *adminv2) Project() adminv2connect.ProjectServiceClient {
	return c.projectservice
}
func (c *adminv2) Size() adminv2connect.SizeServiceClient {
	return c.sizeservice
}
func (c *adminv2) SizeImageConstraint() adminv2connect.SizeImageConstraintServiceClient {
	return c.sizeimageconstraintservice
}
func (c *adminv2) SizeReservation() adminv2connect.SizeReservationServiceClient {
	return c.sizereservationservice
}
func (c *adminv2) Switch() adminv2connect.SwitchServiceClient {
	return c.switchservice
}
func (c *adminv2) Task() adminv2connect.TaskServiceClient {
	return c.taskservice
}
func (c *adminv2) Tenant() adminv2connect.TenantServiceClient {
	return c.tenantservice
}
func (c *adminv2) Token() adminv2connect.TokenServiceClient {
	return c.tokenservice
}
func (c *adminv2) VPN() adminv2connect.VPNServiceClient {
	return c.vpnservice
}

func (c *client) Apiv2() Apiv2 {
	a := &apiv2{
		auditservice: apiv2connect.NewAuditServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		filesystemservice: apiv2connect.NewFilesystemServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		healthservice: apiv2connect.NewHealthServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		imageservice: apiv2connect.NewImageServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		ipservice: apiv2connect.NewIPServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		machineservice: apiv2connect.NewMachineServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		methodservice: apiv2connect.NewMethodServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		networkservice: apiv2connect.NewNetworkServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		partitionservice: apiv2connect.NewPartitionServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		projectservice: apiv2connect.NewProjectServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		projectmemberservice: apiv2connect.NewProjectMemberServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizeservice: apiv2connect.NewSizeServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizeimageconstraintservice: apiv2connect.NewSizeImageConstraintServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		sizereservationservice: apiv2connect.NewSizeReservationServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tenantservice: apiv2connect.NewTenantServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tenantmemberservice: apiv2connect.NewTenantMemberServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tokenservice: apiv2connect.NewTokenServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		userservice: apiv2connect.NewUserServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		versionservice: apiv2connect.NewVersionServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *apiv2) Audit() apiv2connect.AuditServiceClient {
	return c.auditservice
}
func (c *apiv2) Filesystem() apiv2connect.FilesystemServiceClient {
	return c.filesystemservice
}
func (c *apiv2) Health() apiv2connect.HealthServiceClient {
	return c.healthservice
}
func (c *apiv2) Image() apiv2connect.ImageServiceClient {
	return c.imageservice
}
func (c *apiv2) IP() apiv2connect.IPServiceClient {
	return c.ipservice
}
func (c *apiv2) Machine() apiv2connect.MachineServiceClient {
	return c.machineservice
}
func (c *apiv2) Method() apiv2connect.MethodServiceClient {
	return c.methodservice
}
func (c *apiv2) Network() apiv2connect.NetworkServiceClient {
	return c.networkservice
}
func (c *apiv2) Partition() apiv2connect.PartitionServiceClient {
	return c.partitionservice
}
func (c *apiv2) Project() apiv2connect.ProjectServiceClient {
	return c.projectservice
}
func (c *apiv2) ProjectMember() apiv2connect.ProjectMemberServiceClient {
	return c.projectmemberservice
}
func (c *apiv2) Size() apiv2connect.SizeServiceClient {
	return c.sizeservice
}
func (c *apiv2) SizeImageConstraint() apiv2connect.SizeImageConstraintServiceClient {
	return c.sizeimageconstraintservice
}
func (c *apiv2) SizeReservation() apiv2connect.SizeReservationServiceClient {
	return c.sizereservationservice
}
func (c *apiv2) Tenant() apiv2connect.TenantServiceClient {
	return c.tenantservice
}
func (c *apiv2) TenantMember() apiv2connect.TenantMemberServiceClient {
	return c.tenantmemberservice
}
func (c *apiv2) Token() apiv2connect.TokenServiceClient {
	return c.tokenservice
}
func (c *apiv2) User() apiv2connect.UserServiceClient {
	return c.userservice
}
func (c *apiv2) Version() apiv2connect.VersionServiceClient {
	return c.versionservice
}

func (c *client) Infrav2() Infrav2 {
	a := &infrav2{
		bmcservice: infrav2connect.NewBMCServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		bootservice: infrav2connect.NewBootServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		componentservice: infrav2connect.NewComponentServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		eventservice: infrav2connect.NewEventServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		switchservice: infrav2connect.NewSwitchServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *infrav2) BMC() infrav2connect.BMCServiceClient {
	return c.bmcservice
}
func (c *infrav2) Boot() infrav2connect.BootServiceClient {
	return c.bootservice
}
func (c *infrav2) Component() infrav2connect.ComponentServiceClient {
	return c.componentservice
}
func (c *infrav2) Event() infrav2connect.EventServiceClient {
	return c.eventservice
}
func (c *infrav2) Switch() infrav2connect.SwitchServiceClient {
	return c.switchservice
}

func (c *adminv2) EnableMCP(mcps *mcp.Server) error {
	return errors.Join(
		mcpbridge.Register(mcps, adminv2connect.AuditServiceName, c.Audit(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.ComponentServiceName, c.Component(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.FilesystemServiceName, c.Filesystem(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.HousekeepingServiceName, c.Housekeeping(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.ImageServiceName, c.Image(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.IPServiceName, c.IP(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.MachineServiceName, c.Machine(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.NetworkServiceName, c.Network(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.PartitionServiceName, c.Partition(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.ProjectServiceName, c.Project(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.SizeServiceName, c.Size(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.SizeImageConstraintServiceName, c.SizeImageConstraint(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.SizeReservationServiceName, c.SizeReservation(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.SwitchServiceName, c.Switch(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.TaskServiceName, c.Task(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.TenantServiceName, c.Tenant(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.TokenServiceName, c.Token(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, adminv2connect.VPNServiceName, c.VPN(), mcpbridge.Options{}),
	)
}

func (c *apiv2) EnableMCP(mcps *mcp.Server) error {
	return errors.Join(
		mcpbridge.Register(mcps, apiv2connect.AuditServiceName, c.Audit(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.FilesystemServiceName, c.Filesystem(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.HealthServiceName, c.Health(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.ImageServiceName, c.Image(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.IPServiceName, c.IP(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.MachineServiceName, c.Machine(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.MethodServiceName, c.Method(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.NetworkServiceName, c.Network(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.PartitionServiceName, c.Partition(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.ProjectServiceName, c.Project(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.ProjectMemberServiceName, c.ProjectMember(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.SizeServiceName, c.Size(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.SizeImageConstraintServiceName, c.SizeImageConstraint(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.SizeReservationServiceName, c.SizeReservation(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.TenantServiceName, c.Tenant(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.TenantMemberServiceName, c.TenantMember(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.TokenServiceName, c.Token(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.UserServiceName, c.User(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, apiv2connect.VersionServiceName, c.Version(), mcpbridge.Options{}),
	)
}

func (c *infrav2) EnableMCP(mcps *mcp.Server) error {
	return errors.Join(
		mcpbridge.Register(mcps, infrav2connect.BMCServiceName, c.BMC(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, infrav2connect.BootServiceName, c.Boot(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, infrav2connect.ComponentServiceName, c.Component(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, infrav2connect.EventServiceName, c.Event(), mcpbridge.Options{}),
		mcpbridge.Register(mcps, infrav2connect.SwitchServiceName, c.Switch(), mcpbridge.Options{}),
	)
}
