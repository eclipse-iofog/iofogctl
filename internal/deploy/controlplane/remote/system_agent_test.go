package deployremotecontrolplane

import (
	"testing"

	"github.com/eclipse-iofog/iofog-go-sdk/v3/pkg/client"
	rsc "github.com/eclipse-iofog/iofogctl/internal/resource"
	iutil "github.com/eclipse-iofog/iofogctl/internal/util"
	"github.com/eclipse-iofog/iofogctl/pkg/iofog"
	"github.com/stretchr/testify/require"
)

func TestBuildFirstSystemAgentConfig_DefaultsNative(t *testing.T) {
	ctrl := &rsc.RemoteController{Name: "remote-1", Host: "10.0.0.1"}
	cfg := buildFirstSystemAgentConfig(nil, ctrl, &rsc.SystemAgentConfig{})

	require.NotNil(t, cfg.IsSystem)
	require.True(t, *cfg.IsSystem)
	require.NotNil(t, cfg.DeploymentType)
	require.Equal(t, deploymentTypeNative, *cfg.DeploymentType)
	require.NotNil(t, cfg.UpstreamRouters)
	require.Empty(t, *cfg.UpstreamRouters)
	require.NotNil(t, cfg.UpstreamNatsServers)
	require.Empty(t, *cfg.UpstreamNatsServers)
	require.Equal(t, iofog.RouterModeInterior, *cfg.RouterMode)
	require.Equal(t, iofog.NatsModeServer, *cfg.NatsMode)
}

func TestBuildNextSystemAgentConfig_DefaultUpstream(t *testing.T) {
	ctrl := &rsc.RemoteController{Name: "remote-2", Host: "10.0.0.2"}
	cfg := buildNextSystemAgentConfig(nil, ctrl, &rsc.SystemAgentConfig{})

	require.NotNil(t, cfg.UpstreamRouters)
	require.Equal(t, []string{"default-router"}, *cfg.UpstreamRouters)
	require.NotNil(t, cfg.UpstreamNatsServers)
	require.Equal(t, []string{"default-nats-hub"}, *cfg.UpstreamNatsServers)
	require.Equal(t, deploymentTypeNative, *cfg.DeploymentType)
}

func TestBuildNextSystemAgentConfig_AppendsDefaultUpstream(t *testing.T) {
	ctrl := &rsc.RemoteController{Name: "remote-2", Host: "10.0.0.2"}
	upstreamRouters := []string{"custom-router"}
	upstreamNats := []string{"custom-nats"}
	sys := &rsc.SystemAgentConfig{
		AgentConfiguration: &rsc.AgentConfiguration{
			AgentConfiguration: client.AgentConfiguration{
				UpstreamRouters:     &upstreamRouters,
				UpstreamNatsServers: &upstreamNats,
			},
		},
	}

	cfg := buildNextSystemAgentConfig(nil, ctrl, sys)
	require.Equal(t, []string{"custom-router", "default-router"}, *cfg.UpstreamRouters)
	require.Equal(t, []string{"custom-nats", "default-nats-hub"}, *cfg.UpstreamNatsServers)
}

func TestBuildFirstSystemAgentConfig_ContainerWhenImageSet(t *testing.T) {
	ctrl := &rsc.RemoteController{Name: "remote-1", Host: "10.0.0.1"}
	sys := &rsc.SystemAgentConfig{
		Package: rsc.Package{
			Container: rsc.RemoteContainer{Image: "ghcr.io/example/edgelet:1.0"},
		},
	}
	cfg := buildFirstSystemAgentConfig(nil, ctrl, sys)
	require.Equal(t, deploymentTypeContainer, *cfg.DeploymentType)
}

func TestBuildFirstSystemAgentConfig_ForcesSystem(t *testing.T) {
	ctrl := &rsc.RemoteController{Name: "remote-1", Host: "10.0.0.1"}
	sys := &rsc.SystemAgentConfig{
		AgentConfiguration: &rsc.AgentConfiguration{
			AgentConfiguration: client.AgentConfiguration{
				IsSystem: iutil.MakeBoolPtr(false),
			},
		},
	}
	cfg := buildFirstSystemAgentConfig(nil, ctrl, sys)
	require.True(t, *cfg.IsSystem)
}

func TestSystemAgentConfigHost(t *testing.T) {
	const loadBalancerURL = "https://lb.example.com:51121"
	tests := []struct {
		name           string
		sshHost        string
		publicURL      string
		endpoint       string
		configuredHost *string
		want           string
	}{
		{name: "SSH host without publicUrl", sshHost: "10.0.0.5", want: "10.0.0.5"},
		{name: "SSH host before publicUrl and endpoint", sshHost: "10.0.0.5", publicURL: loadBalancerURL, endpoint: loadBalancerURL, want: "10.0.0.5"},
		{name: "configured host first", sshHost: "10.0.0.5", publicURL: loadBalancerURL, configuredHost: iutil.MakeStrPtr("203.0.113.7"), want: "203.0.113.7"},
		{name: "blank configured host counts as not set", sshHost: "10.0.0.5", publicURL: loadBalancerURL, configuredHost: iutil.MakeStrPtr(" "), want: "10.0.0.5"},
		{name: "loopback SSH host uses publicUrl without port", sshHost: "127.0.0.1", publicURL: "https://10.0.0.5:51121", endpoint: "https://10.0.0.6:51121", want: "10.0.0.5"},
		{name: "loopback SSH host uses IPv6 publicUrl without port", sshHost: "localhost", publicURL: "https://[2001:db8::5]:51121", want: "2001:db8::5"},
		{name: "loopback SSH host and publicUrl use endpoint without port", sshHost: "127.0.0.1", publicURL: "https://localhost:51121", endpoint: "10.0.0.6:51121", want: "10.0.0.6"},
		{name: "loopback SSH host without another address", sshHost: "127.0.0.1", want: "127.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cp := &rsc.RemoteControlPlane{
				Endpoint:   tt.endpoint,
				Controller: rsc.LocalControllerSpec{ControllerConfig: rsc.ControllerConfig{PublicUrl: tt.publicURL}},
			}
			ctrl := &rsc.RemoteController{Name: "remote-1", Host: tt.sshHost}
			withConfig := &rsc.SystemAgentConfig{
				AgentConfiguration: &rsc.AgentConfiguration{
					AgentConfiguration: client.AgentConfiguration{Host: tt.configuredHost},
				},
			}

			first := buildFirstSystemAgentConfig(cp, ctrl, withConfig)
			require.NotNil(t, first.Host)
			require.Equal(t, tt.want, *first.Host)
			next := buildNextSystemAgentConfig(cp, ctrl, withConfig)
			require.NotNil(t, next.Host)
			require.Equal(t, tt.want, *next.Host)

			if tt.configuredHost != nil {
				return
			}
			first = buildFirstSystemAgentConfig(cp, ctrl, &rsc.SystemAgentConfig{})
			require.NotNil(t, first.Host)
			require.Equal(t, tt.want, *first.Host)
			next = buildNextSystemAgentConfig(cp, ctrl, &rsc.SystemAgentConfig{})
			require.NotNil(t, next.Host)
			require.Equal(t, tt.want, *next.Host)
		})
	}
}

func TestStoredSystemAgentKeepsSSHHost(t *testing.T) {
	tests := []struct {
		name           string
		sshHost        string
		configuredHost *string
		wantRegistered string
	}{
		{name: "configured host", sshHost: "10.0.0.5", configuredHost: iutil.MakeStrPtr("203.0.113.7"), wantRegistered: "203.0.113.7"},
		{name: "SSH tunnel on loopback", sshHost: "127.0.0.1", wantRegistered: "lb.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cp := &rsc.RemoteControlPlane{
				Controller: rsc.LocalControllerSpec{ControllerConfig: rsc.ControllerConfig{PublicUrl: "https://lb.example.com:51121"}},
			}
			ctrl := &rsc.RemoteController{
				Name: "remote-1",
				Host: tt.sshHost,
				SystemAgent: &rsc.SystemAgentConfig{
					AgentConfiguration: &rsc.AgentConfiguration{
						AgentConfiguration: client.AgentConfiguration{Host: tt.configuredHost},
					},
				},
			}
			cfg := buildFirstSystemAgentConfig(cp, ctrl, ctrl.SystemAgent)

			agent := newStoredSystemAgent(cp, ctrl, cfg, "https://lb.example.com:51121", "uuid-1")
			require.Equal(t, tt.sshHost, agent.Host)
			require.NotNil(t, agent.Config.Host)
			require.Equal(t, tt.wantRegistered, *agent.Config.Host)
		})
	}
}
