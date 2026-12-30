package types

import (
	"github.com/gin-gonic/gin"
	ingressTypes "github.com/tuxounet/k2-sdk/kernel/network/ingress/types"
	runtimeTypes "github.com/tuxounet/k2-sdk/types"
)

type ContainerDefinition struct {
	Name       string                        `json:"name"`
	Order      int                           `json:"order"`
	Image      string                        `json:"image"`
	Command    *[]string                     `json:"command"`
	Volumes    []*ContainerDefinitionVolume  `json:"volumes"`
	Ingresses  []*ContainerDefinitionIngress `json:"ingresses"`
	Ports      []*ContainerDefinitionPort    `json:"ports"`
	Env        map[string]string             `json:"env"`
	Capacities *[]ContainerCapacity          `json:"capacities"`
	Security   *ContainerDefinitionSecurity  `json:"security"`
	Networks   *[]string                     `json:"network,omitempty"`
	Optional   bool                          `json:"optional,omitempty"`
}

type ContainerDefinitionSecurity struct {
	Privileged bool   `json:"privileged"`
	RunAsUser  string `json:"runAsUser"`
}

type ContainerDefinitionIngress struct {
	ContainerPort int                                                      `json:"containerPort"`
	Path          string                                                   `json:"path"`
	RewritePath   *string                                                  `json:"rewritePath,omitempty"`
	AccessPolicy  runtimeTypes.IAccessPolicy                               `json:"accessPolicy"`
	CustomHandler func(def ingressTypes.IngressDefinition) gin.HandlerFunc `json:"-"`
}

type ContainerDefinitionPort struct {
	ContainerPort string `json:"containerPort"`
	Protocol      string `json:"protocol"`
	HostAddress   string `json:"hostAddress"`
	HostPort      string `json:"hostPort"`
}

type ContainerDefinitionVolume struct {
	Name          string                           `json:"name,omitempty"`
	ContainerPath string                           `json:"containerPath"`
	Binding       ContainerDefinitionVolumeBinding `json:"target"`
}
type ContainerDefinitionVolumeBindingType string

const (
	ContainerDefinitionVolumeBindingTypeMount     ContainerDefinitionVolumeBindingType = "mount"
	ContainerDefinitionVolumeBindingTypeEphemeral ContainerDefinitionVolumeBindingType = "ephemeral"
	ContainerDefinitionVolumeBindingTypeContent   ContainerDefinitionVolumeBindingType = "content"
)

type ContainerDefinitionVolumeBinding struct {
	Type     ContainerDefinitionVolumeBindingType `json:"type"`
	HostPath string                               `json:"hostPath"`
	Content  string                               `json:"content"`
}

type ContainerCapacityAction string

const (
	ContainerCapacityActionAdd    ContainerCapacityAction = "add"
	ContainerCapacityActionRemove ContainerCapacityAction = "remove"
)

type ContainerCapacity struct {
	Name   string                  `json:"name"`
	Action ContainerCapacityAction `json:"action"`
}
