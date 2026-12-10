/*
 * Zenlayer.com Inc.
 * Copyright (c) 2014-2022 All Rights Reserved.
 */
package zks

import (
	"github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"
)

const (
	APIVersion = "2026-12-01"
	SERVICE    = "zks"
)

type Client struct {
	common.Client
}

func NewClientWithSecretKey(secretKeyId, secretKeyPassword string) (client *Client, err error) {
	return NewClient(common.NewConfig(), secretKeyId, secretKeyPassword)
}

func NewClient(config *common.Config, secretKeyId, secretKeyPassword string) (client *Client, err error) {
	client = &Client{}

	err = client.InitWithCredential(common.NewCredential(secretKeyId, secretKeyPassword))
	if err != nil {
		return nil, err
	}
	err = client.WithConfig(config)

	if err != nil {
		return nil, err
	}
	return client, nil
}

func NewClientWithToken(token string) (client *Client, err error) {
	return NewClientWithTokenAndConfig(common.NewConfig(), token)
}

func NewClientWithTokenAndConfig(config *common.Config, token string) (client *Client, err error) {
	client = &Client{}

	err = client.InitWithTokenCredential(common.NewTokenCredential(token))
	if err != nil {
		return nil, err
	}
	err = client.WithConfig(config)

	if err != nil {
		return nil, err
	}
	return client, nil
}


func NewDescribeKubernetesServiceStatusRequest() (request *DescribeKubernetesServiceStatusRequest) {
	request = &DescribeKubernetesServiceStatusRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeKubernetesServiceStatus")

	return
}

func NewDescribeKubernetesServiceStatusResponse() (response *DescribeKubernetesServiceStatusResponse) {
	response = &DescribeKubernetesServiceStatusResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeKubernetesServiceStatus 查询当前团队是否已授权Kubernetes服务。
func (c *Client) DescribeKubernetesServiceStatus(request *DescribeKubernetesServiceStatusRequest) (response *DescribeKubernetesServiceStatusResponse, err error) {
	response = NewDescribeKubernetesServiceStatusResponse()
	err = c.ApiCall(request, response)
	return
}

func NewEnableKubernetesServiceRequest() (request *EnableKubernetesServiceRequest) {
	request = &EnableKubernetesServiceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "EnableKubernetesService")

	return
}

func NewEnableKubernetesServiceResponse() (response *EnableKubernetesServiceResponse) {
	response = &EnableKubernetesServiceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// EnableKubernetesService 为当前账号开通托管Kubernetes服务，授权平台以您的账号在云上创建集群所需的网络、负载均衡等资源。
func (c *Client) EnableKubernetesService(request *EnableKubernetesServiceRequest) (response *EnableKubernetesServiceResponse, err error) {
	response = NewEnableKubernetesServiceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterRegionsRequest() (request *DescribeClusterRegionsRequest) {
	request = &DescribeClusterRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterRegions")

	return
}

func NewDescribeClusterRegionsResponse() (response *DescribeClusterRegionsResponse) {
	response = &DescribeClusterRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterRegions 查询支持创建集群的节点。
func (c *Client) DescribeClusterRegions(request *DescribeClusterRegionsRequest) (response *DescribeClusterRegionsResponse, err error) {
	response = NewDescribeClusterRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterSpecsRequest() (request *DescribeClusterSpecsRequest) {
	request = &DescribeClusterSpecsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterSpecs")

	return
}

func NewDescribeClusterSpecsResponse() (response *DescribeClusterSpecsResponse) {
	response = &DescribeClusterSpecsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterSpecs 查询可用于创建集群的规格及其能力与管理费。
func (c *Client) DescribeClusterSpecs(request *DescribeClusterSpecsRequest) (response *DescribeClusterSpecsResponse, err error) {
	response = NewDescribeClusterSpecsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeKubernetesVersionsRequest() (request *DescribeKubernetesVersionsRequest) {
	request = &DescribeKubernetesVersionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeKubernetesVersions")

	return
}

func NewDescribeKubernetesVersionsResponse() (response *DescribeKubernetesVersionsResponse) {
	response = &DescribeKubernetesVersionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeKubernetesVersions 查询节点支持的Kubernetes版本。
func (c *Client) DescribeKubernetesVersions(request *DescribeKubernetesVersionsRequest) (response *DescribeKubernetesVersionsResponse, err error) {
	response = NewDescribeKubernetesVersionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceCreateClusterRequest() (request *InquiryPriceCreateClusterRequest) {
	request = &InquiryPriceCreateClusterRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceCreateCluster")

	return
}

func NewInquiryPriceCreateClusterResponse() (response *InquiryPriceCreateClusterResponse) {
	response = &InquiryPriceCreateClusterResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceCreateCluster 查询创建集群的价格，包括集群管理费，以及创建在您账号下的负载均衡、NAT网关、弹性公网IP等依赖资源的价格。
func (c *Client) InquiryPriceCreateCluster(request *InquiryPriceCreateClusterRequest) (response *InquiryPriceCreateClusterResponse, err error) {
	response = NewInquiryPriceCreateClusterResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateClusterRequest() (request *CreateClusterRequest) {
	request = &CreateClusterRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateCluster")

	return
}

func NewCreateClusterResponse() (response *CreateClusterResponse) {
	response = &CreateClusterResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateCluster 创建托管Kubernetes集群。
func (c *Client) CreateCluster(request *CreateClusterRequest) (response *CreateClusterResponse, err error) {
	response = NewCreateClusterResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClustersRequest() (request *DescribeClustersRequest) {
	request = &DescribeClustersRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusters")

	return
}

func NewDescribeClustersResponse() (response *DescribeClustersResponse) {
	response = &DescribeClustersResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusters 查询集群列表。
func (c *Client) DescribeClusters(request *DescribeClustersRequest) (response *DescribeClustersResponse, err error) {
	response = NewDescribeClustersResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterDetailRequest() (request *DescribeClusterDetailRequest) {
	request = &DescribeClusterDetailRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterDetail")

	return
}

func NewDescribeClusterDetailResponse() (response *DescribeClusterDetailResponse) {
	response = &DescribeClusterDetailResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterDetail 查询单个集群的详细信息。
func (c *Client) DescribeClusterDetail(request *DescribeClusterDetailRequest) (response *DescribeClusterDetailResponse, err error) {
	response = NewDescribeClusterDetailResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterResourcesRequest() (request *DescribeClusterResourcesRequest) {
	request = &DescribeClusterResourcesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterResources")

	return
}

func NewDescribeClusterResourcesResponse() (response *DescribeClusterResourcesResponse) {
	response = &DescribeClusterResourcesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterResources 查询系统为集群创建的VPC、子网、安全组、负载均衡等关联资源。
func (c *Client) DescribeClusterResources(request *DescribeClusterResourcesRequest) (response *DescribeClusterResourcesResponse, err error) {
	response = NewDescribeClusterResourcesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyClusterEndpointRequest() (request *InquiryPriceModifyClusterEndpointRequest) {
	request = &InquiryPriceModifyClusterEndpointRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyClusterEndpoint")

	return
}

func NewInquiryPriceModifyClusterEndpointResponse() (response *InquiryPriceModifyClusterEndpointResponse) {
	response = &InquiryPriceModifyClusterEndpointResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyClusterEndpoint 查询开启集群API Server公网访问时新建公网IP的价格。
func (c *Client) InquiryPriceModifyClusterEndpoint(request *InquiryPriceModifyClusterEndpointRequest) (response *InquiryPriceModifyClusterEndpointResponse, err error) {
	response = NewInquiryPriceModifyClusterEndpointResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyClusterEndpointRequest() (request *ModifyClusterEndpointRequest) {
	request = &ModifyClusterEndpointRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyClusterEndpoint")

	return
}

func NewModifyClusterEndpointResponse() (response *ModifyClusterEndpointResponse) {
	response = &ModifyClusterEndpointResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyClusterEndpoint 开启或关闭集群API Server的公网访问（异步）。
func (c *Client) ModifyClusterEndpoint(request *ModifyClusterEndpointRequest) (response *ModifyClusterEndpointResponse, err error) {
	response = NewModifyClusterEndpointResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyClusterAttributeRequest() (request *ModifyClusterAttributeRequest) {
	request = &ModifyClusterAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyClusterAttribute")

	return
}

func NewModifyClusterAttributeResponse() (response *ModifyClusterAttributeResponse) {
	response = &ModifyClusterAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyClusterAttribute 修改集群的名称与维护窗口。
func (c *Client) ModifyClusterAttribute(request *ModifyClusterAttributeRequest) (response *ModifyClusterAttributeResponse, err error) {
	response = NewModifyClusterAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteClusterRequest() (request *DeleteClusterRequest) {
	request = &DeleteClusterRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteCluster")

	return
}

func NewDeleteClusterResponse() (response *DeleteClusterResponse) {
	response = &DeleteClusterResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteCluster 删除集群（异步），释放平台为集群创建的资源。
func (c *Client) DeleteCluster(request *DeleteClusterRequest) (response *DeleteClusterResponse, err error) {
	response = NewDeleteClusterResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeWorkerImagesRequest() (request *DescribeWorkerImagesRequest) {
	request = &DescribeWorkerImagesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeWorkerImages")

	return
}

func NewDescribeWorkerImagesResponse() (response *DescribeWorkerImagesResponse) {
	response = &DescribeWorkerImagesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeWorkerImages 查询可用于创建节点池的节点镜像，与集群当前 Kubernetes 版本匹配。
func (c *Client) DescribeWorkerImages(request *DescribeWorkerImagesRequest) (response *DescribeWorkerImagesResponse, err error) {
	response = NewDescribeWorkerImagesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateNodePoolRequest() (request *CreateNodePoolRequest) {
	request = &CreateNodePoolRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateNodePool")

	return
}

func NewCreateNodePoolResponse() (response *CreateNodePoolResponse) {
	response = &CreateNodePoolResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateNodePool 创建节点池，并按初始节点数在您账号下创建 Worker 实例并加入集群。
func (c *Client) CreateNodePool(request *CreateNodePoolRequest) (response *CreateNodePoolResponse, err error) {
	response = NewCreateNodePoolResponse()
	err = c.ApiCall(request, response)
	return
}

func NewScaleNodePoolRequest() (request *ScaleNodePoolRequest) {
	request = &ScaleNodePoolRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ScaleNodePool")

	return
}

func NewScaleNodePoolResponse() (response *ScaleNodePoolResponse) {
	response = &ScaleNodePoolResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ScaleNodePool 为节点池新增节点。
func (c *Client) ScaleNodePool(request *ScaleNodePoolRequest) (response *ScaleNodePoolResponse, err error) {
	response = NewScaleNodePoolResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNodePoolsRequest() (request *DescribeNodePoolsRequest) {
	request = &DescribeNodePoolsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNodePools")

	return
}

func NewDescribeNodePoolsResponse() (response *DescribeNodePoolsResponse) {
	response = &DescribeNodePoolsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNodePools 查询集群的节点池列表。
func (c *Client) DescribeNodePools(request *DescribeNodePoolsRequest) (response *DescribeNodePoolsResponse, err error) {
	response = NewDescribeNodePoolsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterNodesRequest() (request *DescribeClusterNodesRequest) {
	request = &DescribeClusterNodesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterNodes")

	return
}

func NewDescribeClusterNodesResponse() (response *DescribeClusterNodesResponse) {
	response = &DescribeClusterNodesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterNodes 查询集群的 Worker 节点列表。
func (c *Client) DescribeClusterNodes(request *DescribeClusterNodesRequest) (response *DescribeClusterNodesResponse, err error) {
	response = NewDescribeClusterNodesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyNodePoolAttributeRequest() (request *ModifyNodePoolAttributeRequest) {
	request = &ModifyNodePoolAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyNodePoolAttribute")

	return
}

func NewModifyNodePoolAttributeResponse() (response *ModifyNodePoolAttributeResponse) {
	response = &ModifyNodePoolAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyNodePoolAttribute 修改节点池的名称、安全组、子网、节点公网IP、容器运行时与版本，以及节点标签、污点、kubelet 与 containerd 配置。
func (c *Client) ModifyNodePoolAttribute(request *ModifyNodePoolAttributeRequest) (response *ModifyNodePoolAttributeResponse, err error) {
	response = NewModifyNodePoolAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRemoveNodePoolNodesRequest() (request *RemoveNodePoolNodesRequest) {
	request = &RemoveNodePoolNodesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RemoveNodePoolNodes")

	return
}

func NewRemoveNodePoolNodesResponse() (response *RemoveNodePoolNodesResponse) {
	response = &RemoveNodePoolNodesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RemoveNodePoolNodes 排空并移出指定节点（可跨节点池），并释放对应的实例。
func (c *Client) RemoveNodePoolNodes(request *RemoveNodePoolNodesRequest) (response *RemoveNodePoolNodesResponse, err error) {
	response = NewRemoveNodePoolNodesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteNodePoolRequest() (request *DeleteNodePoolRequest) {
	request = &DeleteNodePoolRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteNodePool")

	return
}

func NewDeleteNodePoolResponse() (response *DeleteNodePoolResponse) {
	response = &DeleteNodePoolResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteNodePool 删除节点池，并移出、释放池内全部节点。
func (c *Client) DeleteNodePool(request *DeleteNodePoolRequest) (response *DeleteNodePoolResponse, err error) {
	response = NewDeleteNodePoolResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterUserKubeconfigRequest() (request *DescribeClusterUserKubeconfigRequest) {
	request = &DescribeClusterUserKubeconfigRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterUserKubeconfig")

	return
}

func NewDescribeClusterUserKubeconfigResponse() (response *DescribeClusterUserKubeconfigResponse) {
	response = &DescribeClusterUserKubeconfigResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterUserKubeconfig 为当前用户获取访问集群的 kubeconfig。
func (c *Client) DescribeClusterUserKubeconfig(request *DescribeClusterUserKubeconfigRequest) (response *DescribeClusterUserKubeconfigResponse, err error) {
	response = NewDescribeClusterUserKubeconfigResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterCredentialsRequest() (request *DescribeClusterCredentialsRequest) {
	request = &DescribeClusterCredentialsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterCredentials")

	return
}

func NewDescribeClusterCredentialsResponse() (response *DescribeClusterCredentialsResponse) {
	response = &DescribeClusterCredentialsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterCredentials 查询集群上已签发的访问凭据。
func (c *Client) DescribeClusterCredentials(request *DescribeClusterCredentialsRequest) (response *DescribeClusterCredentialsResponse, err error) {
	response = NewDescribeClusterCredentialsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRevokeClusterCredentialRequest() (request *RevokeClusterCredentialRequest) {
	request = &RevokeClusterCredentialRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RevokeClusterCredential")

	return
}

func NewRevokeClusterCredentialResponse() (response *RevokeClusterCredentialResponse) {
	response = &RevokeClusterCredentialResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RevokeClusterCredential 撤销一张未过期的访问凭据。
func (c *Client) RevokeClusterCredential(request *RevokeClusterCredentialRequest) (response *RevokeClusterCredentialResponse, err error) {
	response = NewRevokeClusterCredentialResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteClusterCredentialRequest() (request *DeleteClusterCredentialRequest) {
	request = &DeleteClusterCredentialRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteClusterCredential")

	return
}

func NewDeleteClusterCredentialResponse() (response *DeleteClusterCredentialResponse) {
	response = &DeleteClusterCredentialResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteClusterCredential 删除一张已过期或已撤销的访问凭据记录。
func (c *Client) DeleteClusterCredential(request *DeleteClusterCredentialRequest) (response *DeleteClusterCredentialResponse, err error) {
	response = NewDeleteClusterCredentialResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeAddonsRequest() (request *DescribeAddonsRequest) {
	request = &DescribeAddonsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeAddons")

	return
}

func NewDescribeAddonsResponse() (response *DescribeAddonsResponse) {
	response = &DescribeAddonsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeAddons 查询指定集群或指定节点与Kubernetes版本可用的组件，以及组件的版本、配置Schema与支持的操作。
func (c *Client) DescribeAddons(request *DescribeAddonsRequest) (response *DescribeAddonsResponse, err error) {
	response = NewDescribeAddonsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeAddonRequest() (request *DescribeAddonRequest) {
	request = &DescribeAddonRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeAddon")

	return
}

func NewDescribeAddonResponse() (response *DescribeAddonResponse) {
	response = &DescribeAddonResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeAddon 查询组件指定版本或最新版本的信息，以及可升级到的更新版本。
func (c *Client) DescribeAddon(request *DescribeAddonRequest) (response *DescribeAddonResponse, err error) {
	response = NewDescribeAddonResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterAddonsRequest() (request *DescribeClusterAddonsRequest) {
	request = &DescribeClusterAddonsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterAddons")

	return
}

func NewDescribeClusterAddonsResponse() (response *DescribeClusterAddonsResponse) {
	response = &DescribeClusterAddonsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterAddons 查询集群中已安装的组件及其状态。
func (c *Client) DescribeClusterAddons(request *DescribeClusterAddonsRequest) (response *DescribeClusterAddonsResponse, err error) {
	response = NewDescribeClusterAddonsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInstallClusterAddonsRequest() (request *InstallClusterAddonsRequest) {
	request = &InstallClusterAddonsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InstallClusterAddons")

	return
}

func NewInstallClusterAddonsResponse() (response *InstallClusterAddonsResponse) {
	response = &InstallClusterAddonsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InstallClusterAddons 在集群中安装一个或多个组件（异步）。
func (c *Client) InstallClusterAddons(request *InstallClusterAddonsRequest) (response *InstallClusterAddonsResponse, err error) {
	response = NewInstallClusterAddonsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyClusterAddonRequest() (request *ModifyClusterAddonRequest) {
	request = &ModifyClusterAddonRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyClusterAddon")

	return
}

func NewModifyClusterAddonResponse() (response *ModifyClusterAddonResponse) {
	response = &ModifyClusterAddonResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyClusterAddon 修改集群中已安装组件的配置（异步）。
func (c *Client) ModifyClusterAddon(request *ModifyClusterAddonRequest) (response *ModifyClusterAddonResponse, err error) {
	response = NewModifyClusterAddonResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUpgradeClusterAddonsRequest() (request *UpgradeClusterAddonsRequest) {
	request = &UpgradeClusterAddonsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UpgradeClusterAddons")

	return
}

func NewUpgradeClusterAddonsResponse() (response *UpgradeClusterAddonsResponse) {
	response = &UpgradeClusterAddonsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UpgradeClusterAddons 将集群中的一个或多个组件升级到指定版本（异步）。
func (c *Client) UpgradeClusterAddons(request *UpgradeClusterAddonsRequest) (response *UpgradeClusterAddonsResponse, err error) {
	response = NewUpgradeClusterAddonsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUninstallClusterAddonsRequest() (request *UninstallClusterAddonsRequest) {
	request = &UninstallClusterAddonsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UninstallClusterAddons")

	return
}

func NewUninstallClusterAddonsResponse() (response *UninstallClusterAddonsResponse) {
	response = &UninstallClusterAddonsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UninstallClusterAddons 卸载集群中的一个或多个组件（异步）。
func (c *Client) UninstallClusterAddons(request *UninstallClusterAddonsRequest) (response *UninstallClusterAddonsResponse, err error) {
	response = NewUninstallClusterAddonsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterTasksRequest() (request *DescribeClusterTasksRequest) {
	request = &DescribeClusterTasksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterTasks")

	return
}

func NewDescribeClusterTasksResponse() (response *DescribeClusterTasksResponse) {
	response = &DescribeClusterTasksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterTasks 查询集群的任务列表，不含阶段明细。
func (c *Client) DescribeClusterTasks(request *DescribeClusterTasksRequest) (response *DescribeClusterTasksResponse, err error) {
	response = NewDescribeClusterTasksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterTaskDetailRequest() (request *DescribeClusterTaskDetailRequest) {
	request = &DescribeClusterTaskDetailRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterTaskDetail")

	return
}

func NewDescribeClusterTaskDetailResponse() (response *DescribeClusterTaskDetailResponse) {
	response = &DescribeClusterTaskDetailResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterTaskDetail 查询集群任务的详情，含全部阶段的进度。
func (c *Client) DescribeClusterTaskDetail(request *DescribeClusterTaskDetailRequest) (response *DescribeClusterTaskDetailResponse, err error) {
	response = NewDescribeClusterTaskDetailResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterRolesRequest() (request *DescribeClusterRolesRequest) {
	request = &DescribeClusterRolesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterRoles")

	return
}

func NewDescribeClusterRolesResponse() (response *DescribeClusterRolesResponse) {
	response = &DescribeClusterRolesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterRoles 查询可授予用户的角色，包含预置角色和集群里已有的自定义角色。
func (c *Client) DescribeClusterRoles(request *DescribeClusterRolesRequest) (response *DescribeClusterRolesResponse, err error) {
	response = NewDescribeClusterRolesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterNamespacesRequest() (request *DescribeClusterNamespacesRequest) {
	request = &DescribeClusterNamespacesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterNamespaces")

	return
}

func NewDescribeClusterNamespacesResponse() (response *DescribeClusterNamespacesResponse) {
	response = &DescribeClusterNamespacesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterNamespaces 查询集群里的命名空间。
func (c *Client) DescribeClusterNamespaces(request *DescribeClusterNamespacesRequest) (response *DescribeClusterNamespacesResponse, err error) {
	response = NewDescribeClusterNamespacesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterUserPermissionsRequest() (request *DescribeClusterUserPermissionsRequest) {
	request = &DescribeClusterUserPermissionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterUserPermissions")

	return
}

func NewDescribeClusterUserPermissionsResponse() (response *DescribeClusterUserPermissionsResponse) {
	response = &DescribeClusterUserPermissionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterUserPermissions 按用户或按集群查询授权。
func (c *Client) DescribeClusterUserPermissions(request *DescribeClusterUserPermissionsRequest) (response *DescribeClusterUserPermissionsResponse, err error) {
	response = NewDescribeClusterUserPermissionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeClusterUsersRequest() (request *DescribeClusterUsersRequest) {
	request = &DescribeClusterUsersRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeClusterUsers")

	return
}

func NewDescribeClusterUsersResponse() (response *DescribeClusterUsersResponse) {
	response = &DescribeClusterUsersResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeClusterUsers 按用户汇总查询在集群上有授权的用户。
func (c *Client) DescribeClusterUsers(request *DescribeClusterUsersRequest) (response *DescribeClusterUsersResponse, err error) {
	response = NewDescribeClusterUsersResponse()
	err = c.ApiCall(request, response)
	return
}

func NewGrantClusterPermissionsRequest() (request *GrantClusterPermissionsRequest) {
	request = &GrantClusterPermissionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "GrantClusterPermissions")

	return
}

func NewGrantClusterPermissionsResponse() (response *GrantClusterPermissionsResponse) {
	response = &GrantClusterPermissionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// GrantClusterPermissions 给一个或多个用户授予集群的权限（异步）。
func (c *Client) GrantClusterPermissions(request *GrantClusterPermissionsRequest) (response *GrantClusterPermissionsResponse, err error) {
	response = NewGrantClusterPermissionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRevokeClusterPermissionsRequest() (request *RevokeClusterPermissionsRequest) {
	request = &RevokeClusterPermissionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RevokeClusterPermissions")

	return
}

func NewRevokeClusterPermissionsResponse() (response *RevokeClusterPermissionsResponse) {
	response = &RevokeClusterPermissionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RevokeClusterPermissions 撤销用户在集群上的授权（异步）。
func (c *Client) RevokeClusterPermissions(request *RevokeClusterPermissionsRequest) (response *RevokeClusterPermissionsResponse, err error) {
	response = NewRevokeClusterPermissionsResponse()
	err = c.ApiCall(request, response)
	return
}

