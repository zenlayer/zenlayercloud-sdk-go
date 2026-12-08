/*
 * Zenlayer.com Inc.
 * Copyright (c) 2014-2022 All Rights Reserved.
 */
package zec

import (
	"github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"
)

const (
	APIVersion = "2025-09-01"
	SERVICE    = "zec"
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


func NewDescribeZonesRequest() (request *DescribeZonesRequest) {
	request = &DescribeZonesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeZones")

	return
}

func NewDescribeZonesResponse() (response *DescribeZonesResponse) {
	response = &DescribeZonesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeZones 查询可用区信息。包括名称，所属的节点等。
func (c *Client) DescribeZones(request *DescribeZonesRequest) (response *DescribeZonesResponse, err error) {
	response = NewDescribeZonesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeRegionsRequest() (request *DescribeRegionsRequest) {
	request = &DescribeRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeRegions")

	return
}

func NewDescribeRegionsResponse() (response *DescribeRegionsResponse) {
	response = &DescribeRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeRegions 查询节点信息。包括名称、所属的行政区划等。
func (c *Client) DescribeRegions(request *DescribeRegionsRequest) (response *DescribeRegionsResponse, err error) {
	response = NewDescribeRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeZoneInstanceConfigInfosRequest() (request *DescribeZoneInstanceConfigInfosRequest) {
	request = &DescribeZoneInstanceConfigInfosRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeZoneInstanceConfigInfos")

	return
}

func NewDescribeZoneInstanceConfigInfosResponse() (response *DescribeZoneInstanceConfigInfosResponse) {
	response = &DescribeZoneInstanceConfigInfosResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeZoneInstanceConfigInfos 查询可用区售卖的机型规格及价格信息。
func (c *Client) DescribeZoneInstanceConfigInfos(request *DescribeZoneInstanceConfigInfosRequest) (response *DescribeZoneInstanceConfigInfosResponse, err error) {
	response = NewDescribeZoneInstanceConfigInfosResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeVmInventoryCapacityRequest() (request *DescribeVmInventoryCapacityRequest) {
	request = &DescribeVmInventoryCapacityRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeVmInventoryCapacity")

	return
}

func NewDescribeVmInventoryCapacityResponse() (response *DescribeVmInventoryCapacityResponse) {
	response = &DescribeVmInventoryCapacityResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeVmInventoryCapacity 查询各节点VM库存容量级别信息。
func (c *Client) DescribeVmInventoryCapacity(request *DescribeVmInventoryCapacityRequest) (response *DescribeVmInventoryCapacityResponse, err error) {
	response = NewDescribeVmInventoryCapacityResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeTimeZonesRequest() (request *DescribeTimeZonesRequest) {
	request = &DescribeTimeZonesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeTimeZones")

	return
}

func NewDescribeTimeZonesResponse() (response *DescribeTimeZonesResponse) {
	response = &DescribeTimeZonesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeTimeZones 查询创建实例时可选的时区列表。
func (c *Client) DescribeTimeZones(request *DescribeTimeZonesRequest) (response *DescribeTimeZonesResponse, err error) {
	response = NewDescribeTimeZonesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceCreateInstanceRequest() (request *InquiryPriceCreateInstanceRequest) {
	request = &InquiryPriceCreateInstanceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceCreateInstance")

	return
}

func NewInquiryPriceCreateInstanceResponse() (response *InquiryPriceCreateInstanceResponse) {
	response = &InquiryPriceCreateInstanceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceCreateInstance 查询创建虚拟机实例的价格。
func (c *Client) InquiryPriceCreateInstance(request *InquiryPriceCreateInstanceRequest) (response *InquiryPriceCreateInstanceResponse, err error) {
	response = NewInquiryPriceCreateInstanceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateZecInstancesRequest() (request *CreateZecInstancesRequest) {
	request = &CreateZecInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateZecInstances")

	return
}

func NewCreateZecInstancesResponse() (response *CreateZecInstancesResponse) {
	response = &CreateZecInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateZecInstances 创建一台或多台虚拟机实例。
func (c *Client) CreateZecInstances(request *CreateZecInstancesRequest) (response *CreateZecInstancesResponse, err error) {
	response = NewCreateZecInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeInstancesRequest() (request *DescribeInstancesRequest) {
	request = &DescribeInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeInstances")

	return
}

func NewDescribeInstancesResponse() (response *DescribeInstancesResponse) {
	response = &DescribeInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeInstances 查询一台或多台虚拟机实例的信息。用户可以根据实例ID、实例名称等条件来查询实例的详细信息。
func (c *Client) DescribeInstances(request *DescribeInstancesRequest) (response *DescribeInstancesResponse, err error) {
	response = NewDescribeInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeInstancesStatusRequest() (request *DescribeInstancesStatusRequest) {
	request = &DescribeInstancesStatusRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeInstancesStatus")

	return
}

func NewDescribeInstancesStatusResponse() (response *DescribeInstancesStatusResponse) {
	response = &DescribeInstancesStatusResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeInstancesStatus 批量查询一个或多个弹性计算实例的当前运行状态，支持按实例ID列表和资源组筛选，支持分页查询。
func (c *Client) DescribeInstancesStatus(request *DescribeInstancesStatusRequest) (response *DescribeInstancesStatusResponse, err error) {
	response = NewDescribeInstancesStatusResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyInstancesAttributeRequest() (request *ModifyInstancesAttributeRequest) {
	request = &ModifyInstancesAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyInstancesAttribute")

	return
}

func NewModifyInstancesAttributeResponse() (response *ModifyInstancesAttributeResponse) {
	response = &ModifyInstancesAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyInstancesAttribute 修改实例属性（名称）。
func (c *Client) ModifyInstancesAttribute(request *ModifyInstancesAttributeRequest) (response *ModifyInstancesAttributeResponse, err error) {
	response = NewModifyInstancesAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStartInstancesRequest() (request *StartInstancesRequest) {
	request = &StartInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StartInstances")

	return
}

func NewStartInstancesResponse() (response *StartInstancesResponse) {
	response = &StartInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StartInstances 启动一台或多台虚拟机实例。
func (c *Client) StartInstances(request *StartInstancesRequest) (response *StartInstancesResponse, err error) {
	response = NewStartInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStopInstancesRequest() (request *StopInstancesRequest) {
	request = &StopInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StopInstances")

	return
}

func NewStopInstancesResponse() (response *StopInstancesResponse) {
	response = &StopInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StopInstances 关闭一台或多台虚拟机实例。
func (c *Client) StopInstances(request *StopInstancesRequest) (response *StopInstancesResponse, err error) {
	response = NewStopInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRebootInstancesRequest() (request *RebootInstancesRequest) {
	request = &RebootInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RebootInstances")

	return
}

func NewRebootInstancesResponse() (response *RebootInstancesResponse) {
	response = &RebootInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RebootInstances 重启虚拟机实例。
func (c *Client) RebootInstances(request *RebootInstancesRequest) (response *RebootInstancesResponse, err error) {
	response = NewRebootInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResetInstancePasswordRequest() (request *ResetInstancePasswordRequest) {
	request = &ResetInstancePasswordRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResetInstancePassword")

	return
}

func NewResetInstancePasswordResponse() (response *ResetInstancePasswordResponse) {
	response = &ResetInstancePasswordResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResetInstancePassword 重置一台虚拟机实例密码。
func (c *Client) ResetInstancePassword(request *ResetInstancePasswordRequest) (response *ResetInstancePasswordResponse, err error) {
	response = NewResetInstancePasswordResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResetInstanceRequest() (request *ResetInstanceRequest) {
	request = &ResetInstanceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResetInstance")

	return
}

func NewResetInstanceResponse() (response *ResetInstanceResponse) {
	response = &ResetInstanceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResetInstance 重装一台虚拟机实例操作系统。
func (c *Client) ResetInstance(request *ResetInstanceRequest) (response *ResetInstanceResponse, err error) {
	response = NewResetInstanceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResetInstancesRequest() (request *ResetInstancesRequest) {
	request = &ResetInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResetInstances")

	return
}

func NewResetInstancesResponse() (response *ResetInstancesResponse) {
	response = &ResetInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResetInstances 对一批弹性计算实例执行操作系统重装，可重新指定镜像、登录方式（密码或密钥对）、时区及实例名称。
func (c *Client) ResetInstances(request *ResetInstancesRequest) (response *ResetInstancesResponse, err error) {
	response = NewResetInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStartIpForwardRequest() (request *StartIpForwardRequest) {
	request = &StartIpForwardRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StartIpForward")

	return
}

func NewStartIpForwardResponse() (response *StartIpForwardResponse) {
	response = &StartIpForwardResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StartIpForward 为指定弹性计算实例开启IP转发，开启后该实例可作为路由器或网关转发来自其他资源的网络流量。
func (c *Client) StartIpForward(request *StartIpForwardRequest) (response *StartIpForwardResponse, err error) {
	response = NewStartIpForwardResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStopIpForwardRequest() (request *StopIpForwardRequest) {
	request = &StopIpForwardRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StopIpForward")

	return
}

func NewStopIpForwardResponse() (response *StopIpForwardResponse) {
	response = &StopIpForwardResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StopIpForward 为指定弹性计算实例关闭IP转发功能，关闭后该实例将不再转发非本机目的地的网络流量。
func (c *Client) StopIpForward(request *StopIpForwardRequest) (response *StopIpForwardResponse, err error) {
	response = NewStopIpForwardResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStartAgentMonitorRequest() (request *StartAgentMonitorRequest) {
	request = &StartAgentMonitorRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StartAgentMonitor")

	return
}

func NewStartAgentMonitorResponse() (response *StartAgentMonitorResponse) {
	response = &StartAgentMonitorResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StartAgentMonitor 为指定弹性计算实例开启QEMU Guest Agent（QGA）监控数据采集，开启后可通过监控接口获取实例内部性能指标数据。
func (c *Client) StartAgentMonitor(request *StartAgentMonitorRequest) (response *StartAgentMonitorResponse, err error) {
	response = NewStartAgentMonitorResponse()
	err = c.ApiCall(request, response)
	return
}

func NewStopAgentMonitorRequest() (request *StopAgentMonitorRequest) {
	request = &StopAgentMonitorRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "StopAgentMonitor")

	return
}

func NewStopAgentMonitorResponse() (response *StopAgentMonitorResponse) {
	response = &StopAgentMonitorResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// StopAgentMonitor 为指定弹性计算实例关闭QEMU Guest Agent（QGA）监控数据采集功能，关闭后将无法通过监控接口获取实例内部性能数据。
func (c *Client) StopAgentMonitor(request *StopAgentMonitorRequest) (response *StopAgentMonitorResponse, err error) {
	response = NewStopAgentMonitorResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyInstanceTypeRequest() (request *ModifyInstanceTypeRequest) {
	request = &ModifyInstanceTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyInstanceType")

	return
}

func NewModifyInstanceTypeResponse() (response *ModifyInstanceTypeResponse) {
	response = &ModifyInstanceTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyInstanceType 将指定弹性计算实例的规格变更为目标规格。
func (c *Client) ModifyInstanceType(request *ModifyInstanceTypeRequest) (response *ModifyInstanceTypeResponse, err error) {
	response = NewModifyInstanceTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewChangeNicNetworkTypeRequest() (request *ChangeNicNetworkTypeRequest) {
	request = &ChangeNicNetworkTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ChangeNicNetworkType")

	return
}

func NewChangeNicNetworkTypeResponse() (response *ChangeNicNetworkTypeResponse) {
	response = &ChangeNicNetworkTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ChangeNicNetworkType 更改实例的网卡模式。
func (c *Client) ChangeNicNetworkType(request *ChangeNicNetworkTypeRequest) (response *ChangeNicNetworkTypeResponse, err error) {
	response = NewChangeNicNetworkTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewReleaseInstancesRequest() (request *ReleaseInstancesRequest) {
	request = &ReleaseInstancesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ReleaseInstances")

	return
}

func NewReleaseInstancesResponse() (response *ReleaseInstancesResponse) {
	response = &ReleaseInstancesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ReleaseInstances 销毁一台或多台虚拟机实例。
func (c *Client) ReleaseInstances(request *ReleaseInstancesRequest) (response *ReleaseInstancesResponse, err error) {
	response = NewReleaseInstancesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeVncUrlRequest() (request *DescribeVncUrlRequest) {
	request = &DescribeVncUrlRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeVncUrl")

	return
}

func NewDescribeVncUrlResponse() (response *DescribeVncUrlResponse) {
	response = &DescribeVncUrlResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeVncUrl 查询指定实例的VNC登录地址。
func (c *Client) DescribeVncUrl(request *DescribeVncUrlRequest) (response *DescribeVncUrlResponse, err error) {
	response = NewDescribeVncUrlResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeInstanceMonitorDataRequest() (request *DescribeInstanceMonitorDataRequest) {
	request = &DescribeInstanceMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeInstanceMonitorData")

	return
}

func NewDescribeInstanceMonitorDataResponse() (response *DescribeInstanceMonitorDataResponse) {
	response = &DescribeInstanceMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeInstanceMonitorData 查询一段时间的实例的监控指标数据。包括CPU、内存等相关指标数据。
func (c *Client) DescribeInstanceMonitorData(request *DescribeInstanceMonitorDataRequest) (response *DescribeInstanceMonitorDataResponse, err error) {
	response = NewDescribeInstanceMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyInstanceTypeRequest() (request *InquiryPriceModifyInstanceTypeRequest) {
	request = &InquiryPriceModifyInstanceTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyInstanceType")

	return
}

func NewInquiryPriceModifyInstanceTypeResponse() (response *InquiryPriceModifyInstanceTypeResponse) {
	response = &InquiryPriceModifyInstanceTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyInstanceType 查询变更实例规格后的价格，同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyInstanceType(request *InquiryPriceModifyInstanceTypeRequest) (response *InquiryPriceModifyInstanceTypeResponse, err error) {
	response = NewInquiryPriceModifyInstanceTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeZoneGpuInstanceConfigInfosRequest() (request *DescribeZoneGpuInstanceConfigInfosRequest) {
	request = &DescribeZoneGpuInstanceConfigInfosRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeZoneGpuInstanceConfigInfos")

	return
}

func NewDescribeZoneGpuInstanceConfigInfosResponse() (response *DescribeZoneGpuInstanceConfigInfosResponse) {
	response = &DescribeZoneGpuInstanceConfigInfosResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeZoneGpuInstanceConfigInfos 查询可用区售卖的GPU规格信息。
func (c *Client) DescribeZoneGpuInstanceConfigInfos(request *DescribeZoneGpuInstanceConfigInfosRequest) (response *DescribeZoneGpuInstanceConfigInfosResponse, err error) {
	response = NewDescribeZoneGpuInstanceConfigInfosResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeZoneAcceleratorConfigInfosRequest() (request *DescribeZoneAcceleratorConfigInfosRequest) {
	request = &DescribeZoneAcceleratorConfigInfosRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeZoneAcceleratorConfigInfos")

	return
}

func NewDescribeZoneAcceleratorConfigInfosResponse() (response *DescribeZoneAcceleratorConfigInfosResponse) {
	response = &DescribeZoneAcceleratorConfigInfosResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeZoneAcceleratorConfigInfos 查询可用区售卖的加速卡规格及价格信息。
func (c *Client) DescribeZoneAcceleratorConfigInfos(request *DescribeZoneAcceleratorConfigInfosRequest) (response *DescribeZoneAcceleratorConfigInfosResponse, err error) {
	response = NewDescribeZoneAcceleratorConfigInfosResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeImagesRequest() (request *DescribeImagesRequest) {
	request = &DescribeImagesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeImages")

	return
}

func NewDescribeImagesResponse() (response *DescribeImagesResponse) {
	response = &DescribeImagesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeImages 查询某节点支持的镜像列表。
func (c *Client) DescribeImages(request *DescribeImagesRequest) (response *DescribeImagesResponse, err error) {
	response = NewDescribeImagesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateImageRequest() (request *CreateImageRequest) {
	request = &CreateImageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateImage")

	return
}

func NewCreateImageResponse() (response *CreateImageResponse) {
	response = &CreateImageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateImage 用实例创建自定义镜像。
func (c *Client) CreateImage(request *CreateImageRequest) (response *CreateImageResponse, err error) {
	response = NewCreateImageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCustomImagesRequest() (request *DescribeCustomImagesRequest) {
	request = &DescribeCustomImagesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCustomImages")

	return
}

func NewDescribeCustomImagesResponse() (response *DescribeCustomImagesResponse) {
	response = &DescribeCustomImagesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCustomImages 查询当前账号下的自定义镜像列表。
func (c *Client) DescribeCustomImages(request *DescribeCustomImagesRequest) (response *DescribeCustomImagesResponse, err error) {
	response = NewDescribeCustomImagesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyImagesAttributesRequest() (request *ModifyImagesAttributesRequest) {
	request = &ModifyImagesAttributesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyImagesAttributes")

	return
}

func NewModifyImagesAttributesResponse() (response *ModifyImagesAttributesResponse) {
	response = &ModifyImagesAttributesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyImagesAttributes 修改自定义镜像属性。
func (c *Client) ModifyImagesAttributes(request *ModifyImagesAttributesRequest) (response *ModifyImagesAttributesResponse, err error) {
	response = NewModifyImagesAttributesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteImagesRequest() (request *DeleteImagesRequest) {
	request = &DeleteImagesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteImages")

	return
}

func NewDeleteImagesResponse() (response *DeleteImagesResponse) {
	response = &DeleteImagesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteImages 删除一个或多个镜像。
func (c *Client) DeleteImages(request *DeleteImagesRequest) (response *DeleteImagesResponse, err error) {
	response = NewDeleteImagesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCopyImageRequest() (request *CopyImageRequest) {
	request = &CopyImageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CopyImage")

	return
}

func NewCopyImageResponse() (response *CopyImageResponse) {
	response = &CopyImageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CopyImage 将自定义镜像复制到指定区域列表。
func (c *Client) CopyImage(request *CopyImageRequest) (response *CopyImageResponse, err error) {
	response = NewCopyImageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteImageCopyRequest() (request *DeleteImageCopyRequest) {
	request = &DeleteImageCopyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteImageCopy")

	return
}

func NewDeleteImageCopyResponse() (response *DeleteImageCopyResponse) {
	response = &DeleteImageCopyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteImageCopy 删除镜像在指定区域的副本。
func (c *Client) DeleteImageCopy(request *DeleteImageCopyRequest) (response *DeleteImageCopyResponse, err error) {
	response = NewDeleteImageCopyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeImageCopyProgressRequest() (request *DescribeImageCopyProgressRequest) {
	request = &DescribeImageCopyProgressRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeImageCopyProgress")

	return
}

func NewDescribeImageCopyProgressResponse() (response *DescribeImageCopyProgressResponse) {
	response = &DescribeImageCopyProgressResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeImageCopyProgress 查询自定义镜像在各个目标区域的复制进度。
func (c *Client) DescribeImageCopyProgress(request *DescribeImageCopyProgressRequest) (response *DescribeImageCopyProgressResponse, err error) {
	response = NewDescribeImageCopyProgressResponse()
	err = c.ApiCall(request, response)
	return
}

func NewImportImageRequest() (request *ImportImageRequest) {
	request = &ImportImageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ImportImage")

	return
}

func NewImportImageResponse() (response *ImportImageResponse) {
	response = &ImportImageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ImportImage 通过镜像文件下载链接导入自定义镜像，导入完成后自动分发到指定节点。
func (c *Client) ImportImage(request *ImportImageRequest) (response *ImportImageResponse, err error) {
	response = NewImportImageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDiskRegionsRequest() (request *DescribeDiskRegionsRequest) {
	request = &DescribeDiskRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDiskRegions")

	return
}

func NewDescribeDiskRegionsResponse() (response *DescribeDiskRegionsResponse) {
	response = &DescribeDiskRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDiskRegions 查询支持售卖云硬盘的节点列表。
func (c *Client) DescribeDiskRegions(request *DescribeDiskRegionsRequest) (response *DescribeDiskRegionsResponse, err error) {
	response = NewDescribeDiskRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDiskCategoryRequest() (request *DescribeDiskCategoryRequest) {
	request = &DescribeDiskCategoryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDiskCategory")

	return
}

func NewDescribeDiskCategoryResponse() (response *DescribeDiskCategoryResponse) {
	response = &DescribeDiskCategoryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDiskCategory 查询指定可用区支持售卖的云硬盘类型。
func (c *Client) DescribeDiskCategory(request *DescribeDiskCategoryRequest) (response *DescribeDiskCategoryResponse, err error) {
	response = NewDescribeDiskCategoryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceCreateDisksRequest() (request *InquiryPriceCreateDisksRequest) {
	request = &InquiryPriceCreateDisksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceCreateDisks")

	return
}

func NewInquiryPriceCreateDisksResponse() (response *InquiryPriceCreateDisksResponse) {
	response = &InquiryPriceCreateDisksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceCreateDisks 创建一块或多块云硬盘的询价。
func (c *Client) InquiryPriceCreateDisks(request *InquiryPriceCreateDisksRequest) (response *InquiryPriceCreateDisksResponse, err error) {
	response = NewInquiryPriceCreateDisksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDisksRequest() (request *DescribeDisksRequest) {
	request = &DescribeDisksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDisks")

	return
}

func NewDescribeDisksResponse() (response *DescribeDisksResponse) {
	response = &DescribeDisksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDisks 查询云盘的列表信息。
func (c *Client) DescribeDisks(request *DescribeDisksRequest) (response *DescribeDisksResponse, err error) {
	response = NewDescribeDisksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateDisksRequest() (request *CreateDisksRequest) {
	request = &CreateDisksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateDisks")

	return
}

func NewCreateDisksResponse() (response *CreateDisksResponse) {
	response = &CreateDisksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateDisks 创建一个或多个云硬盘。
func (c *Client) CreateDisks(request *CreateDisksRequest) (response *CreateDisksResponse, err error) {
	response = NewCreateDisksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAttachDisksRequest() (request *AttachDisksRequest) {
	request = &AttachDisksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AttachDisks")

	return
}

func NewAttachDisksResponse() (response *AttachDisksResponse) {
	response = &AttachDisksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AttachDisks 将一块或多块云硬盘挂载到指定实例上。
func (c *Client) AttachDisks(request *AttachDisksRequest) (response *AttachDisksResponse, err error) {
	response = NewAttachDisksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDetachDisksRequest() (request *DetachDisksRequest) {
	request = &DetachDisksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DetachDisks")

	return
}

func NewDetachDisksResponse() (response *DetachDisksResponse) {
	response = &DetachDisksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DetachDisks 将云硬盘从主机实例上卸载。
func (c *Client) DetachDisks(request *DetachDisksRequest) (response *DetachDisksResponse, err error) {
	response = NewDetachDisksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyDisksAttributesRequest() (request *ModifyDisksAttributesRequest) {
	request = &ModifyDisksAttributesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyDisksAttributes")

	return
}

func NewModifyDisksAttributesResponse() (response *ModifyDisksAttributesResponse) {
	response = &ModifyDisksAttributesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyDisksAttributes 修改一块或多块云硬盘属性。当前接口只支持修改名称。
func (c *Client) ModifyDisksAttributes(request *ModifyDisksAttributesRequest) (response *ModifyDisksAttributesResponse, err error) {
	response = NewModifyDisksAttributesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResizeDiskRequest() (request *ResizeDiskRequest) {
	request = &ResizeDiskRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResizeDisk")

	return
}

func NewResizeDiskResponse() (response *ResizeDiskResponse) {
	response = &ResizeDiskResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResizeDisk 将一个云硬盘扩容到指定大小。
func (c *Client) ResizeDisk(request *ResizeDiskRequest) (response *ResizeDiskResponse, err error) {
	response = NewResizeDiskResponse()
	err = c.ApiCall(request, response)
	return
}

func NewReleaseDiskRequest() (request *ReleaseDiskRequest) {
	request = &ReleaseDiskRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ReleaseDisk")

	return
}

func NewReleaseDiskResponse() (response *ReleaseDiskResponse) {
	response = &ReleaseDiskResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ReleaseDisk 释放一块云硬盘。
func (c *Client) ReleaseDisk(request *ReleaseDiskRequest) (response *ReleaseDiskResponse, err error) {
	response = NewReleaseDiskResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewDiskRequest() (request *RenewDiskRequest) {
	request = &RenewDiskRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewDisk")

	return
}

func NewRenewDiskResponse() (response *RenewDiskResponse) {
	response = &RenewDiskResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewDisk 恢复处于回收状态的云硬盘，使其重新可用。仅可恢复保留期内的已删除云硬盘，超出保留期后资源将被彻底销毁。
func (c *Client) RenewDisk(request *RenewDiskRequest) (response *RenewDiskResponse, err error) {
	response = NewRenewDiskResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyDisksResourceGroupRequest() (request *ModifyDisksResourceGroupRequest) {
	request = &ModifyDisksResourceGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyDisksResourceGroup")

	return
}

func NewModifyDisksResourceGroupResponse() (response *ModifyDisksResourceGroupResponse) {
	response = &ModifyDisksResourceGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyDisksResourceGroup 修改云硬盘所属的资源组。
func (c *Client) ModifyDisksResourceGroup(request *ModifyDisksResourceGroupRequest) (response *ModifyDisksResourceGroupResponse, err error) {
	response = NewModifyDisksResourceGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDiskMonitorDataRequest() (request *DescribeDiskMonitorDataRequest) {
	request = &DescribeDiskMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDiskMonitorData")

	return
}

func NewDescribeDiskMonitorDataResponse() (response *DescribeDiskMonitorDataResponse) {
	response = &DescribeDiskMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDiskMonitorData 查询一段时间的云硬盘的监控指标数据。
func (c *Client) DescribeDiskMonitorData(request *DescribeDiskMonitorDataRequest) (response *DescribeDiskMonitorDataResponse, err error) {
	response = NewDescribeDiskMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceResizeDiskRequest() (request *InquiryPriceResizeDiskRequest) {
	request = &InquiryPriceResizeDiskRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceResizeDisk")

	return
}

func NewInquiryPriceResizeDiskResponse() (response *InquiryPriceResizeDiskResponse) {
	response = &InquiryPriceResizeDiskResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceResizeDisk 查询云硬盘扩容后的新价格。同时通过previousPrices返回扩容前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceResizeDisk(request *InquiryPriceResizeDiskRequest) (response *InquiryPriceResizeDiskResponse, err error) {
	response = NewInquiryPriceResizeDiskResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeLocalDiskSpecsRequest() (request *DescribeLocalDiskSpecsRequest) {
	request = &DescribeLocalDiskSpecsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeLocalDiskSpecs")

	return
}

func NewDescribeLocalDiskSpecsResponse() (response *DescribeLocalDiskSpecsResponse) {
	response = &DescribeLocalDiskSpecsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeLocalDiskSpecs 查询指定可用区可售的本地盘规格。本地盘只能在创建实例时购买，按固定容量档位售卖。
func (c *Client) DescribeLocalDiskSpecs(request *DescribeLocalDiskSpecsRequest) (response *DescribeLocalDiskSpecsResponse, err error) {
	response = NewDescribeLocalDiskSpecsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeSnapshotsRequest() (request *DescribeSnapshotsRequest) {
	request = &DescribeSnapshotsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeSnapshots")

	return
}

func NewDescribeSnapshotsResponse() (response *DescribeSnapshotsResponse) {
	response = &DescribeSnapshotsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeSnapshots 查询快照的详细信息。
func (c *Client) DescribeSnapshots(request *DescribeSnapshotsRequest) (response *DescribeSnapshotsResponse, err error) {
	response = NewDescribeSnapshotsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateSnapshotRequest() (request *CreateSnapshotRequest) {
	request = &CreateSnapshotRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateSnapshot")

	return
}

func NewCreateSnapshotResponse() (response *CreateSnapshotResponse) {
	response = &CreateSnapshotResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateSnapshot 对指定云盘创建快照。
func (c *Client) CreateSnapshot(request *CreateSnapshotRequest) (response *CreateSnapshotResponse, err error) {
	response = NewCreateSnapshotResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySnapshotsAttributeRequest() (request *ModifySnapshotsAttributeRequest) {
	request = &ModifySnapshotsAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySnapshotsAttribute")

	return
}

func NewModifySnapshotsAttributeResponse() (response *ModifySnapshotsAttributeResponse) {
	response = &ModifySnapshotsAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySnapshotsAttribute 修改指定快照的属性。
func (c *Client) ModifySnapshotsAttribute(request *ModifySnapshotsAttributeRequest) (response *ModifySnapshotsAttributeResponse, err error) {
	response = NewModifySnapshotsAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewApplySnapshotRequest() (request *ApplySnapshotRequest) {
	request = &ApplySnapshotRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ApplySnapshot")

	return
}

func NewApplySnapshotResponse() (response *ApplySnapshotResponse) {
	response = &ApplySnapshotResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ApplySnapshot 将快照回滚到其所属的云硬盘。
func (c *Client) ApplySnapshot(request *ApplySnapshotRequest) (response *ApplySnapshotResponse, err error) {
	response = NewApplySnapshotResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteSnapshotsRequest() (request *DeleteSnapshotsRequest) {
	request = &DeleteSnapshotsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteSnapshots")

	return
}

func NewDeleteSnapshotsResponse() (response *DeleteSnapshotsResponse) {
	response = &DeleteSnapshotsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteSnapshots 删除指定快照集合。
func (c *Client) DeleteSnapshots(request *DeleteSnapshotsRequest) (response *DeleteSnapshotsResponse, err error) {
	response = NewDeleteSnapshotsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateAutoSnapshotPolicyRequest() (request *CreateAutoSnapshotPolicyRequest) {
	request = &CreateAutoSnapshotPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateAutoSnapshotPolicy")

	return
}

func NewCreateAutoSnapshotPolicyResponse() (response *CreateAutoSnapshotPolicyResponse) {
	response = &CreateAutoSnapshotPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateAutoSnapshotPolicy 创建一个自动快照策略。
func (c *Client) CreateAutoSnapshotPolicy(request *CreateAutoSnapshotPolicyRequest) (response *CreateAutoSnapshotPolicyResponse, err error) {
	response = NewCreateAutoSnapshotPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeAutoSnapshotPoliciesRequest() (request *DescribeAutoSnapshotPoliciesRequest) {
	request = &DescribeAutoSnapshotPoliciesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeAutoSnapshotPolicies")

	return
}

func NewDescribeAutoSnapshotPoliciesResponse() (response *DescribeAutoSnapshotPoliciesResponse) {
	response = &DescribeAutoSnapshotPoliciesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeAutoSnapshotPolicies 查询自动快照策略的列表数据。
func (c *Client) DescribeAutoSnapshotPolicies(request *DescribeAutoSnapshotPoliciesRequest) (response *DescribeAutoSnapshotPoliciesResponse, err error) {
	response = NewDescribeAutoSnapshotPoliciesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewApplyAutoSnapshotPolicyRequest() (request *ApplyAutoSnapshotPolicyRequest) {
	request = &ApplyAutoSnapshotPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ApplyAutoSnapshotPolicy")

	return
}

func NewApplyAutoSnapshotPolicyResponse() (response *ApplyAutoSnapshotPolicyResponse) {
	response = &ApplyAutoSnapshotPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ApplyAutoSnapshotPolicy 将一块或多块云硬盘添加到指定的自动快照策略。
func (c *Client) ApplyAutoSnapshotPolicy(request *ApplyAutoSnapshotPolicyRequest) (response *ApplyAutoSnapshotPolicyResponse, err error) {
	response = NewApplyAutoSnapshotPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCancelAutoSnapshotPolicyRequest() (request *CancelAutoSnapshotPolicyRequest) {
	request = &CancelAutoSnapshotPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CancelAutoSnapshotPolicy")

	return
}

func NewCancelAutoSnapshotPolicyResponse() (response *CancelAutoSnapshotPolicyResponse) {
	response = &CancelAutoSnapshotPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CancelAutoSnapshotPolicy 将一块或多块云硬盘从指定的自动快照策略中移除。
func (c *Client) CancelAutoSnapshotPolicy(request *CancelAutoSnapshotPolicyRequest) (response *CancelAutoSnapshotPolicyResponse, err error) {
	response = NewCancelAutoSnapshotPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyAutoSnapshotPolicyRequest() (request *ModifyAutoSnapshotPolicyRequest) {
	request = &ModifyAutoSnapshotPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyAutoSnapshotPolicy")

	return
}

func NewModifyAutoSnapshotPolicyResponse() (response *ModifyAutoSnapshotPolicyResponse) {
	response = &ModifyAutoSnapshotPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyAutoSnapshotPolicy 修改自动快照策略的基本信息。
func (c *Client) ModifyAutoSnapshotPolicy(request *ModifyAutoSnapshotPolicyRequest) (response *ModifyAutoSnapshotPolicyResponse, err error) {
	response = NewModifyAutoSnapshotPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteAutoSnapshotPoliciesRequest() (request *DeleteAutoSnapshotPoliciesRequest) {
	request = &DeleteAutoSnapshotPoliciesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteAutoSnapshotPolicies")

	return
}

func NewDeleteAutoSnapshotPoliciesResponse() (response *DeleteAutoSnapshotPoliciesResponse) {
	response = &DeleteAutoSnapshotPoliciesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteAutoSnapshotPolicies 删除指定的自动快照策略。
func (c *Client) DeleteAutoSnapshotPolicies(request *DeleteAutoSnapshotPoliciesRequest) (response *DeleteAutoSnapshotPoliciesResponse, err error) {
	response = NewDeleteAutoSnapshotPoliciesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNetworkInterfaceRegionsRequest() (request *DescribeNetworkInterfaceRegionsRequest) {
	request = &DescribeNetworkInterfaceRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNetworkInterfaceRegions")

	return
}

func NewDescribeNetworkInterfaceRegionsResponse() (response *DescribeNetworkInterfaceRegionsResponse) {
	response = &DescribeNetworkInterfaceRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNetworkInterfaceRegions 查询支持创建网卡的节点列表。
func (c *Client) DescribeNetworkInterfaceRegions(request *DescribeNetworkInterfaceRegionsRequest) (response *DescribeNetworkInterfaceRegionsResponse, err error) {
	response = NewDescribeNetworkInterfaceRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNetworkInterfacesRequest() (request *DescribeNetworkInterfacesRequest) {
	request = &DescribeNetworkInterfacesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNetworkInterfaces")

	return
}

func NewDescribeNetworkInterfacesResponse() (response *DescribeNetworkInterfacesResponse) {
	response = &DescribeNetworkInterfacesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNetworkInterfaces 查询一个或多个指定网卡的信息。用户可以根据网卡ID、网卡名称等信息搜索。
func (c *Client) DescribeNetworkInterfaces(request *DescribeNetworkInterfacesRequest) (response *DescribeNetworkInterfacesResponse, err error) {
	response = NewDescribeNetworkInterfacesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyNetworkInterfaceAttributeRequest() (request *ModifyNetworkInterfaceAttributeRequest) {
	request = &ModifyNetworkInterfaceAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyNetworkInterfaceAttribute")

	return
}

func NewModifyNetworkInterfaceAttributeResponse() (response *ModifyNetworkInterfaceAttributeResponse) {
	response = &ModifyNetworkInterfaceAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyNetworkInterfaceAttribute 修改一张网卡的属性。
func (c *Client) ModifyNetworkInterfaceAttribute(request *ModifyNetworkInterfaceAttributeRequest) (response *ModifyNetworkInterfaceAttributeResponse, err error) {
	response = NewModifyNetworkInterfaceAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyNetworkInterfacesAttributeRequest() (request *ModifyNetworkInterfacesAttributeRequest) {
	request = &ModifyNetworkInterfacesAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyNetworkInterfacesAttribute")

	return
}

func NewModifyNetworkInterfacesAttributeResponse() (response *ModifyNetworkInterfacesAttributeResponse) {
	response = &ModifyNetworkInterfacesAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyNetworkInterfacesAttribute 修改网卡的属性，目前只支持修改网卡的名称。
func (c *Client) ModifyNetworkInterfacesAttribute(request *ModifyNetworkInterfacesAttributeRequest) (response *ModifyNetworkInterfacesAttributeResponse, err error) {
	response = NewModifyNetworkInterfacesAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateNetworkInterfaceRequest() (request *CreateNetworkInterfaceRequest) {
	request = &CreateNetworkInterfaceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateNetworkInterface")

	return
}

func NewCreateNetworkInterfaceResponse() (response *CreateNetworkInterfaceResponse) {
	response = &CreateNetworkInterfaceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateNetworkInterface 创建一张辅助网卡。
func (c *Client) CreateNetworkInterface(request *CreateNetworkInterfaceRequest) (response *CreateNetworkInterfaceResponse, err error) {
	response = NewCreateNetworkInterfaceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteNetworkInterfaceRequest() (request *DeleteNetworkInterfaceRequest) {
	request = &DeleteNetworkInterfaceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteNetworkInterface")

	return
}

func NewDeleteNetworkInterfaceResponse() (response *DeleteNetworkInterfaceResponse) {
	response = &DeleteNetworkInterfaceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteNetworkInterface 删除一张辅助网卡。
func (c *Client) DeleteNetworkInterface(request *DeleteNetworkInterfaceRequest) (response *DeleteNetworkInterfaceResponse, err error) {
	response = NewDeleteNetworkInterfaceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAttachNetworkInterfaceRequest() (request *AttachNetworkInterfaceRequest) {
	request = &AttachNetworkInterfaceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AttachNetworkInterface")

	return
}

func NewAttachNetworkInterfaceResponse() (response *AttachNetworkInterfaceResponse) {
	response = &AttachNetworkInterfaceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AttachNetworkInterface 将一张网卡绑定到指定实例上。
func (c *Client) AttachNetworkInterface(request *AttachNetworkInterfaceRequest) (response *AttachNetworkInterfaceResponse, err error) {
	response = NewAttachNetworkInterfaceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDetachNetworkInterfaceRequest() (request *DetachNetworkInterfaceRequest) {
	request = &DetachNetworkInterfaceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DetachNetworkInterface")

	return
}

func NewDetachNetworkInterfaceResponse() (response *DetachNetworkInterfaceResponse) {
	response = &DetachNetworkInterfaceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DetachNetworkInterface 将一张网卡从实例上解绑。
func (c *Client) DetachNetworkInterface(request *DetachNetworkInterfaceRequest) (response *DetachNetworkInterfaceResponse, err error) {
	response = NewDetachNetworkInterfaceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssignNetworkInterfaceIpv4Request() (request *AssignNetworkInterfaceIpv4Request) {
	request = &AssignNetworkInterfaceIpv4Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssignNetworkInterfaceIpv4")

	return
}

func NewAssignNetworkInterfaceIpv4Response() (response *AssignNetworkInterfaceIpv4Response) {
	response = &AssignNetworkInterfaceIpv4Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssignNetworkInterfaceIpv4 为指定网卡分配一个内网IPv4地址。
func (c *Client) AssignNetworkInterfaceIpv4(request *AssignNetworkInterfaceIpv4Request) (response *AssignNetworkInterfaceIpv4Response, err error) {
	response = NewAssignNetworkInterfaceIpv4Response()
	err = c.ApiCall(request, response)
	return
}

func NewBatchAssignNetworkInterfaceIpv4Request() (request *BatchAssignNetworkInterfaceIpv4Request) {
	request = &BatchAssignNetworkInterfaceIpv4Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "BatchAssignNetworkInterfaceIpv4")

	return
}

func NewBatchAssignNetworkInterfaceIpv4Response() (response *BatchAssignNetworkInterfaceIpv4Response) {
	response = &BatchAssignNetworkInterfaceIpv4Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// BatchAssignNetworkInterfaceIpv4 将一张网卡额外添加内网IPv4地址。
func (c *Client) BatchAssignNetworkInterfaceIpv4(request *BatchAssignNetworkInterfaceIpv4Request) (response *BatchAssignNetworkInterfaceIpv4Response, err error) {
	response = NewBatchAssignNetworkInterfaceIpv4Response()
	err = c.ApiCall(request, response)
	return
}

func NewUnassignNetworkInterfaceIpv4Request() (request *UnassignNetworkInterfaceIpv4Request) {
	request = &UnassignNetworkInterfaceIpv4Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassignNetworkInterfaceIpv4")

	return
}

func NewUnassignNetworkInterfaceIpv4Response() (response *UnassignNetworkInterfaceIpv4Response) {
	response = &UnassignNetworkInterfaceIpv4Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassignNetworkInterfaceIpv4 将网卡上的内网IPv4地址解绑。
func (c *Client) UnassignNetworkInterfaceIpv4(request *UnassignNetworkInterfaceIpv4Request) (response *UnassignNetworkInterfaceIpv4Response, err error) {
	response = NewUnassignNetworkInterfaceIpv4Response()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNetworkInterfaceMonitorDataRequest() (request *DescribeNetworkInterfaceMonitorDataRequest) {
	request = &DescribeNetworkInterfaceMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNetworkInterfaceMonitorData")

	return
}

func NewDescribeNetworkInterfaceMonitorDataResponse() (response *DescribeNetworkInterfaceMonitorDataResponse) {
	response = &DescribeNetworkInterfaceMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNetworkInterfaceMonitorData 查询一段时间内的网卡监控指标数据。包含带宽、包量、丢包、错误包等指标。
func (c *Client) DescribeNetworkInterfaceMonitorData(request *DescribeNetworkInterfaceMonitorDataRequest) (response *DescribeNetworkInterfaceMonitorDataResponse, err error) {
	response = NewDescribeNetworkInterfaceMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewReplaceNetworkInterfacePrimaryIpv4Request() (request *ReplaceNetworkInterfacePrimaryIpv4Request) {
	request = &ReplaceNetworkInterfacePrimaryIpv4Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ReplaceNetworkInterfacePrimaryIpv4")

	return
}

func NewReplaceNetworkInterfacePrimaryIpv4Response() (response *ReplaceNetworkInterfacePrimaryIpv4Response) {
	response = &ReplaceNetworkInterfacePrimaryIpv4Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ReplaceNetworkInterfacePrimaryIpv4 变更网卡当前的主内网IPv4地址。
func (c *Client) ReplaceNetworkInterfacePrimaryIpv4(request *ReplaceNetworkInterfacePrimaryIpv4Request) (response *ReplaceNetworkInterfacePrimaryIpv4Response, err error) {
	response = NewReplaceNetworkInterfacePrimaryIpv4Response()
	err = c.ApiCall(request, response)
	return
}

func NewCreateNetworkInterfacePermissionRequest() (request *CreateNetworkInterfacePermissionRequest) {
	request = &CreateNetworkInterfacePermissionRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateNetworkInterfacePermission")

	return
}

func NewCreateNetworkInterfacePermissionResponse() (response *CreateNetworkInterfacePermissionResponse) {
	response = &CreateNetworkInterfacePermissionResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateNetworkInterfacePermission 授权其他账号把一张网卡绑定到它自己的实例上。
func (c *Client) CreateNetworkInterfacePermission(request *CreateNetworkInterfacePermissionRequest) (response *CreateNetworkInterfacePermissionResponse, err error) {
	response = NewCreateNetworkInterfacePermissionResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNetworkInterfacePermissionsRequest() (request *DescribeNetworkInterfacePermissionsRequest) {
	request = &DescribeNetworkInterfacePermissionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNetworkInterfacePermissions")

	return
}

func NewDescribeNetworkInterfacePermissionsResponse() (response *DescribeNetworkInterfacePermissionsResponse) {
	response = &DescribeNetworkInterfacePermissionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNetworkInterfacePermissions 查询网卡授权给其他账号的记录。
func (c *Client) DescribeNetworkInterfacePermissions(request *DescribeNetworkInterfacePermissionsRequest) (response *DescribeNetworkInterfacePermissionsResponse, err error) {
	response = NewDescribeNetworkInterfacePermissionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteNetworkInterfacePermissionRequest() (request *DeleteNetworkInterfacePermissionRequest) {
	request = &DeleteNetworkInterfacePermissionRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteNetworkInterfacePermission")

	return
}

func NewDeleteNetworkInterfacePermissionResponse() (response *DeleteNetworkInterfacePermissionResponse) {
	response = &DeleteNetworkInterfacePermissionResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteNetworkInterfacePermission 删除一条网卡授权。
func (c *Client) DeleteNetworkInterfacePermission(request *DeleteNetworkInterfacePermissionRequest) (response *DeleteNetworkInterfacePermissionResponse, err error) {
	response = NewDeleteNetworkInterfacePermissionResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribePoolsRequest() (request *DescribePoolsRequest) {
	request = &DescribePoolsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribePools")

	return
}

func NewDescribePoolsResponse() (response *DescribePoolsResponse) {
	response = &DescribePoolsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribePools 查询账户下的公网IP池信息，支持按IP池ID、地域或名称进行筛选，支持分页查询。
func (c *Client) DescribePools(request *DescribePoolsRequest) (response *DescribePoolsResponse, err error) {
	response = NewDescribePoolsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCidrRegionsRequest() (request *DescribeCidrRegionsRequest) {
	request = &DescribeCidrRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCidrRegions")

	return
}

func NewDescribeCidrRegionsResponse() (response *DescribeCidrRegionsResponse) {
	response = &DescribeCidrRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCidrRegions 查询支持售卖CIDR的节点信息。
func (c *Client) DescribeCidrRegions(request *DescribeCidrRegionsRequest) (response *DescribeCidrRegionsResponse, err error) {
	response = NewDescribeCidrRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCidrPriceRequest() (request *DescribeCidrPriceRequest) {
	request = &DescribeCidrPriceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCidrPrice")

	return
}

func NewDescribeCidrPriceResponse() (response *DescribeCidrPriceResponse) {
	response = &DescribeCidrPriceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCidrPrice 查询创建IPv4 CIDR地址块的价格。
func (c *Client) DescribeCidrPrice(request *DescribeCidrPriceRequest) (response *DescribeCidrPriceResponse, err error) {
	response = NewDescribeCidrPriceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCidrsRequest() (request *DescribeCidrsRequest) {
	request = &DescribeCidrsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCidrs")

	return
}

func NewDescribeCidrsResponse() (response *DescribeCidrsResponse) {
	response = &DescribeCidrsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCidrs 查询一个或多个IPv4 CIDR地址块的详细信息。
func (c *Client) DescribeCidrs(request *DescribeCidrsRequest) (response *DescribeCidrsResponse, err error) {
	response = NewDescribeCidrsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateCidrRequest() (request *CreateCidrRequest) {
	request = &CreateCidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateCidr")

	return
}

func NewCreateCidrResponse() (response *CreateCidrResponse) {
	response = &CreateCidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateCidr 创建IPv4 CIDR地址段。
func (c *Client) CreateCidr(request *CreateCidrRequest) (response *CreateCidrResponse, err error) {
	response = NewCreateCidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyCidrAttributeRequest() (request *ModifyCidrAttributeRequest) {
	request = &ModifyCidrAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyCidrAttribute")

	return
}

func NewModifyCidrAttributeResponse() (response *ModifyCidrAttributeResponse) {
	response = &ModifyCidrAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyCidrAttribute 修改IPv4 CIDR地址段的属性。目前只能修改名称。
func (c *Client) ModifyCidrAttribute(request *ModifyCidrAttributeRequest) (response *ModifyCidrAttributeResponse, err error) {
	response = NewModifyCidrAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteCidrRequest() (request *DeleteCidrRequest) {
	request = &DeleteCidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteCidr")

	return
}

func NewDeleteCidrResponse() (response *DeleteCidrResponse) {
	response = &DeleteCidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteCidr 删除IPv4 CIDR地址段。
func (c *Client) DeleteCidr(request *DeleteCidrRequest) (response *DeleteCidrResponse, err error) {
	response = NewDeleteCidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteCidrsRequest() (request *DeleteCidrsRequest) {
	request = &DeleteCidrsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteCidrs")

	return
}

func NewDeleteCidrsResponse() (response *DeleteCidrsResponse) {
	response = &DeleteCidrsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteCidrs 删除一个或多个IPv4 CIDR地址块。
func (c *Client) DeleteCidrs(request *DeleteCidrsRequest) (response *DeleteCidrsResponse, err error) {
	response = NewDeleteCidrsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewIpv6CidrRequest() (request *RenewIpv6CidrRequest) {
	request = &RenewIpv6CidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewIpv6Cidr")

	return
}

func NewRenewIpv6CidrResponse() (response *RenewIpv6CidrResponse) {
	response = &RenewIpv6CidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewIpv6Cidr 恢复处于回收状态的IPv6 CIDR地址段，使其重新可用。
func (c *Client) RenewIpv6Cidr(request *RenewIpv6CidrRequest) (response *RenewIpv6CidrResponse, err error) {
	response = NewRenewIpv6CidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeIpv6CidrsRequest() (request *DescribeIpv6CidrsRequest) {
	request = &DescribeIpv6CidrsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeIpv6Cidrs")

	return
}

func NewDescribeIpv6CidrsResponse() (response *DescribeIpv6CidrsResponse) {
	response = &DescribeIpv6CidrsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeIpv6Cidrs 查询账户下的IPv6 CIDR地址块信息，支持按CIDR ID、地域、名称、地址段筛选，支持标签过滤和分页查询。
func (c *Client) DescribeIpv6Cidrs(request *DescribeIpv6CidrsRequest) (response *DescribeIpv6CidrsResponse, err error) {
	response = NewDescribeIpv6CidrsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteIpv6CidrRequest() (request *DeleteIpv6CidrRequest) {
	request = &DeleteIpv6CidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteIpv6Cidr")

	return
}

func NewDeleteIpv6CidrResponse() (response *DeleteIpv6CidrResponse) {
	response = &DeleteIpv6CidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteIpv6Cidr 删除指定的IPv6 CIDR地址块。
func (c *Client) DeleteIpv6Cidr(request *DeleteIpv6CidrRequest) (response *DeleteIpv6CidrResponse, err error) {
	response = NewDeleteIpv6CidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewCidrRequest() (request *RenewCidrRequest) {
	request = &RenewCidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewCidr")

	return
}

func NewRenewCidrResponse() (response *RenewCidrResponse) {
	response = &RenewCidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewCidr 恢复处于回收状态的IPv4 CIDR地址段，使其重新可用。
func (c *Client) RenewCidr(request *RenewCidrRequest) (response *RenewCidrResponse, err error) {
	response = NewRenewCidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateByoipRequest() (request *CreateByoipRequest) {
	request = &CreateByoipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateByoip")

	return
}

func NewCreateByoipResponse() (response *CreateByoipResponse) {
	response = &CreateByoipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateByoip 提交自带IP段（BYOIP）创建CIDR。返回RPKI校验失败列表。
func (c *Client) CreateByoip(request *CreateByoipRequest) (response *CreateByoipResponse, err error) {
	response = NewCreateByoipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeByoipRegionsRequest() (request *DescribeByoipRegionsRequest) {
	request = &DescribeByoipRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeByoipRegions")

	return
}

func NewDescribeByoipRegionsResponse() (response *DescribeByoipRegionsResponse) {
	response = &DescribeByoipRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeByoipRegions 返回支持售卖BYOIP的区域及对应网段、网络类型等信息。
func (c *Client) DescribeByoipRegions(request *DescribeByoipRegionsRequest) (response *DescribeByoipRegionsResponse, err error) {
	response = NewDescribeByoipRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeByoipPriceRequest() (request *DescribeByoipPriceRequest) {
	request = &DescribeByoipPriceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeByoipPrice")

	return
}

func NewDescribeByoipPriceResponse() (response *DescribeByoipPriceResponse) {
	response = &DescribeByoipPriceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeByoipPrice 根据宣告IP段、区域、线路类型等查询BYOIP价格。
func (c *Client) DescribeByoipPrice(request *DescribeByoipPriceRequest) (response *DescribeByoipPriceResponse, err error) {
	response = NewDescribeByoipPriceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeIpv6CidrPriceRequest() (request *DescribeIpv6CidrPriceRequest) {
	request = &DescribeIpv6CidrPriceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeIpv6CidrPrice")

	return
}

func NewDescribeIpv6CidrPriceResponse() (response *DescribeIpv6CidrPriceResponse) {
	response = &DescribeIpv6CidrPriceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeIpv6CidrPrice 查询指定掩码和数量的IPv6 CIDR地址块价格。
func (c *Client) DescribeIpv6CidrPrice(request *DescribeIpv6CidrPriceRequest) (response *DescribeIpv6CidrPriceResponse, err error) {
	response = NewDescribeIpv6CidrPriceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyIpv6CidrAttributeRequest() (request *ModifyIpv6CidrAttributeRequest) {
	request = &ModifyIpv6CidrAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyIpv6CidrAttribute")

	return
}

func NewModifyIpv6CidrAttributeResponse() (response *ModifyIpv6CidrAttributeResponse) {
	response = &ModifyIpv6CidrAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyIpv6CidrAttribute 修改IPv6 CIDR地址段的属性。 目前只能修改名称。
func (c *Client) ModifyIpv6CidrAttribute(request *ModifyIpv6CidrAttributeRequest) (response *ModifyIpv6CidrAttributeResponse, err error) {
	response = NewModifyIpv6CidrAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateIpv6CidrRequest() (request *CreateIpv6CidrRequest) {
	request = &CreateIpv6CidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateIpv6Cidr")

	return
}

func NewCreateIpv6CidrResponse() (response *CreateIpv6CidrResponse) {
	response = &CreateIpv6CidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateIpv6Cidr 购买指定掩码和数量的IPv6 CIDR地址段。
func (c *Client) CreateIpv6Cidr(request *CreateIpv6CidrRequest) (response *CreateIpv6CidrResponse, err error) {
	response = NewCreateIpv6CidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeIpv6CidrNetmasksRequest() (request *DescribeIpv6CidrNetmasksRequest) {
	request = &DescribeIpv6CidrNetmasksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeIpv6CidrNetmasks")

	return
}

func NewDescribeIpv6CidrNetmasksResponse() (response *DescribeIpv6CidrNetmasksResponse) {
	response = &DescribeIpv6CidrNetmasksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeIpv6CidrNetmasks 查询指定节点当前可售的IPv6 CIDR掩码档位、库存与单价。
func (c *Client) DescribeIpv6CidrNetmasks(request *DescribeIpv6CidrNetmasksRequest) (response *DescribeIpv6CidrNetmasksResponse, err error) {
	response = NewDescribeIpv6CidrNetmasksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeIpv6CidrRegionsRequest() (request *DescribeIpv6CidrRegionsRequest) {
	request = &DescribeIpv6CidrRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeIpv6CidrRegions")

	return
}

func NewDescribeIpv6CidrRegionsResponse() (response *DescribeIpv6CidrRegionsResponse) {
	response = &DescribeIpv6CidrRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeIpv6CidrRegions 查询支持售卖IPv6 CIDR地址块的节点信息。
func (c *Client) DescribeIpv6CidrRegions(request *DescribeIpv6CidrRegionsRequest) (response *DescribeIpv6CidrRegionsResponse, err error) {
	response = NewDescribeIpv6CidrRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeByoipRegionAvailabilityRequest() (request *DescribeByoipRegionAvailabilityRequest) {
	request = &DescribeByoipRegionAvailabilityRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeByoipRegionAvailability")

	return
}

func NewDescribeByoipRegionAvailabilityResponse() (response *DescribeByoipRegionAvailabilityResponse) {
	response = &DescribeByoipRegionAvailabilityResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeByoipRegionAvailability 查询各区域各线路的BYOIP支持状态，包括已支持、计划支持和暂不支持。
func (c *Client) DescribeByoipRegionAvailability(request *DescribeByoipRegionAvailabilityRequest) (response *DescribeByoipRegionAvailabilityResponse, err error) {
	response = NewDescribeByoipRegionAvailabilityResponse()
	err = c.ApiCall(request, response)
	return
}

func NewWithdrawCidrAdvertisementRequest() (request *WithdrawCidrAdvertisementRequest) {
	request = &WithdrawCidrAdvertisementRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "WithdrawCidrAdvertisement")

	return
}

func NewWithdrawCidrAdvertisementResponse() (response *WithdrawCidrAdvertisementResponse) {
	response = &WithdrawCidrAdvertisementResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// WithdrawCidrAdvertisement 撤销BYOIP IPv4 CIDR地址块在所在地域的宣告。
func (c *Client) WithdrawCidrAdvertisement(request *WithdrawCidrAdvertisementRequest) (response *WithdrawCidrAdvertisementResponse, err error) {
	response = NewWithdrawCidrAdvertisementResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResumeCidrAdvertisementRequest() (request *ResumeCidrAdvertisementRequest) {
	request = &ResumeCidrAdvertisementRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResumeCidrAdvertisement")

	return
}

func NewResumeCidrAdvertisementResponse() (response *ResumeCidrAdvertisementResponse) {
	response = &ResumeCidrAdvertisementResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResumeCidrAdvertisement 恢复BYOIP IPv4 CIDR地址块在所在地域的宣告。
func (c *Client) ResumeCidrAdvertisement(request *ResumeCidrAdvertisementRequest) (response *ResumeCidrAdvertisementResponse, err error) {
	response = NewResumeCidrAdvertisementResponse()
	err = c.ApiCall(request, response)
	return
}

func NewWithdrawIpv6CidrAdvertisementRequest() (request *WithdrawIpv6CidrAdvertisementRequest) {
	request = &WithdrawIpv6CidrAdvertisementRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "WithdrawIpv6CidrAdvertisement")

	return
}

func NewWithdrawIpv6CidrAdvertisementResponse() (response *WithdrawIpv6CidrAdvertisementResponse) {
	response = &WithdrawIpv6CidrAdvertisementResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// WithdrawIpv6CidrAdvertisement 撤销BYOIP IPv6 CIDR地址块在所在地域的宣告。
func (c *Client) WithdrawIpv6CidrAdvertisement(request *WithdrawIpv6CidrAdvertisementRequest) (response *WithdrawIpv6CidrAdvertisementResponse, err error) {
	response = NewWithdrawIpv6CidrAdvertisementResponse()
	err = c.ApiCall(request, response)
	return
}

func NewResumeIpv6CidrAdvertisementRequest() (request *ResumeIpv6CidrAdvertisementRequest) {
	request = &ResumeIpv6CidrAdvertisementRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ResumeIpv6CidrAdvertisement")

	return
}

func NewResumeIpv6CidrAdvertisementResponse() (response *ResumeIpv6CidrAdvertisementResponse) {
	response = &ResumeIpv6CidrAdvertisementResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ResumeIpv6CidrAdvertisement 恢复BYOIP IPv6 CIDR地址块在所在地域的宣告。
func (c *Client) ResumeIpv6CidrAdvertisement(request *ResumeIpv6CidrAdvertisementRequest) (response *ResumeIpv6CidrAdvertisementResponse, err error) {
	response = NewResumeIpv6CidrAdvertisementResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipNetworkLineTypesRequest() (request *DescribeEipNetworkLineTypesRequest) {
	request = &DescribeEipNetworkLineTypesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipNetworkLineTypes")

	return
}

func NewDescribeEipNetworkLineTypesResponse() (response *DescribeEipNetworkLineTypesResponse) {
	response = &DescribeEipNetworkLineTypesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipNetworkLineTypes 查询EIP支持的IP线路类型列表，可按节点过滤。
func (c *Client) DescribeEipNetworkLineTypes(request *DescribeEipNetworkLineTypesRequest) (response *DescribeEipNetworkLineTypesResponse, err error) {
	response = NewDescribeEipNetworkLineTypesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipRegionsRequest() (request *DescribeEipRegionsRequest) {
	request = &DescribeEipRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipRegions")

	return
}

func NewDescribeEipRegionsResponse() (response *DescribeEipRegionsResponse) {
	response = &DescribeEipRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipRegions 查询支持售卖EIP的区域信息。
func (c *Client) DescribeEipRegions(request *DescribeEipRegionsRequest) (response *DescribeEipRegionsResponse, err error) {
	response = NewDescribeEipRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipInternetChargeTypesRequest() (request *DescribeEipInternetChargeTypesRequest) {
	request = &DescribeEipInternetChargeTypesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipInternetChargeTypes")

	return
}

func NewDescribeEipInternetChargeTypesResponse() (response *DescribeEipInternetChargeTypesResponse) {
	response = &DescribeEipInternetChargeTypesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipInternetChargeTypes 查询EIP支持的网络计费模式。
func (c *Client) DescribeEipInternetChargeTypes(request *DescribeEipInternetChargeTypesRequest) (response *DescribeEipInternetChargeTypesResponse, err error) {
	response = NewDescribeEipInternetChargeTypesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipRemoteRegionsRequest() (request *DescribeEipRemoteRegionsRequest) {
	request = &DescribeEipRemoteRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipRemoteRegions")

	return
}

func NewDescribeEipRemoteRegionsResponse() (response *DescribeEipRemoteRegionsResponse) {
	response = &DescribeEipRemoteRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipRemoteRegions 查询EIP支持的远程指向的节点信息。
func (c *Client) DescribeEipRemoteRegions(request *DescribeEipRemoteRegionsRequest) (response *DescribeEipRemoteRegionsResponse, err error) {
	response = NewDescribeEipRemoteRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipPriceRequest() (request *DescribeEipPriceRequest) {
	request = &DescribeEipPriceRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipPrice")

	return
}

func NewDescribeEipPriceResponse() (response *DescribeEipPriceResponse) {
	response = &DescribeEipPriceResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipPrice 查询创建弹性公网IP的价格。
func (c *Client) DescribeEipPrice(request *DescribeEipPriceRequest) (response *DescribeEipPriceResponse, err error) {
	response = NewDescribeEipPriceResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipsRequest() (request *DescribeEipsRequest) {
	request = &DescribeEipsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEips")

	return
}

func NewDescribeEipsResponse() (response *DescribeEipsResponse) {
	response = &DescribeEipsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEips 指定条件查询已创建的弹性IPv4的信息。用户可以根据ID、名称等信息来搜索。
func (c *Client) DescribeEips(request *DescribeEipsRequest) (response *DescribeEipsResponse, err error) {
	response = NewDescribeEipsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateEipsRequest() (request *CreateEipsRequest) {
	request = &CreateEipsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateEips")

	return
}

func NewCreateEipsResponse() (response *CreateEipsResponse) {
	response = &CreateEipsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateEips 创建弹性公网IP。
func (c *Client) CreateEips(request *CreateEipsRequest) (response *CreateEipsResponse, err error) {
	response = NewCreateEipsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipAttributeRequest() (request *ModifyEipAttributeRequest) {
	request = &ModifyEipAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipAttribute")

	return
}

func NewModifyEipAttributeResponse() (response *ModifyEipAttributeResponse) {
	response = &ModifyEipAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipAttribute 修改弹性公网IP属性。目前该接口支持修改名称。
func (c *Client) ModifyEipAttribute(request *ModifyEipAttributeRequest) (response *ModifyEipAttributeResponse, err error) {
	response = NewModifyEipAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAvailableLanIpRequest() (request *AvailableLanIpRequest) {
	request = &AvailableLanIpRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AvailableLanIp")

	return
}

func NewAvailableLanIpResponse() (response *AvailableLanIpResponse) {
	response = &AvailableLanIpResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AvailableLanIp 查询可与指定弹性公网IP（EIP）进行绑定的弹性网卡（vNIC）及其内网IPv4地址列表。
func (c *Client) AvailableLanIp(request *AvailableLanIpRequest) (response *AvailableLanIpResponse, err error) {
	response = NewAvailableLanIpResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssociateEipAddressRequest() (request *AssociateEipAddressRequest) {
	request = &AssociateEipAddressRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssociateEipAddress")

	return
}

func NewAssociateEipAddressResponse() (response *AssociateEipAddressResponse) {
	response = &AssociateEipAddressResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssociateEipAddress 批量将弹性公网IP（EIP）绑定到同地域的云产品实例上。
func (c *Client) AssociateEipAddress(request *AssociateEipAddressRequest) (response *AssociateEipAddressResponse, err error) {
	response = NewAssociateEipAddressResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassociateEipAddressRequest() (request *UnassociateEipAddressRequest) {
	request = &UnassociateEipAddressRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassociateEipAddress")

	return
}

func NewUnassociateEipAddressResponse() (response *UnassociateEipAddressResponse) {
	response = &UnassociateEipAddressResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassociateEipAddress 将弹性公网IP（EIP）从绑定的云产品上解绑。
func (c *Client) UnassociateEipAddress(request *UnassociateEipAddressRequest) (response *UnassociateEipAddressResponse, err error) {
	response = NewUnassociateEipAddressResponse()
	err = c.ApiCall(request, response)
	return
}

func NewReplaceEipAddressRequest() (request *ReplaceEipAddressRequest) {
	request = &ReplaceEipAddressRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ReplaceEipAddress")

	return
}

func NewReplaceEipAddressResponse() (response *ReplaceEipAddressResponse) {
	response = &ReplaceEipAddressResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ReplaceEipAddress 替换一个或者多个弹性公网IP地址。
func (c *Client) ReplaceEipAddress(request *ReplaceEipAddressRequest) (response *ReplaceEipAddressResponse, err error) {
	response = NewReplaceEipAddressResponse()
	err = c.ApiCall(request, response)
	return
}

func NewChangeEipInternetChargeTypeRequest() (request *ChangeEipInternetChargeTypeRequest) {
	request = &ChangeEipInternetChargeTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ChangeEipInternetChargeType")

	return
}

func NewChangeEipInternetChargeTypeResponse() (response *ChangeEipInternetChargeTypeResponse) {
	response = &ChangeEipInternetChargeTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ChangeEipInternetChargeType 变更弹性公网IP的网络计费模式。
func (c *Client) ChangeEipInternetChargeType(request *ChangeEipInternetChargeTypeRequest) (response *ChangeEipInternetChargeTypeResponse, err error) {
	response = NewChangeEipInternetChargeTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipBandwidthRequest() (request *ModifyEipBandwidthRequest) {
	request = &ModifyEipBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipBandwidth")

	return
}

func NewModifyEipBandwidthResponse() (response *ModifyEipBandwidthResponse) {
	response = &ModifyEipBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipBandwidth 调整弹性公网IP的带宽限速。
func (c *Client) ModifyEipBandwidth(request *ModifyEipBandwidthRequest) (response *ModifyEipBandwidthResponse, err error) {
	response = NewModifyEipBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewChangeEipBindTypeRequest() (request *ChangeEipBindTypeRequest) {
	request = &ChangeEipBindTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ChangeEipBindType")

	return
}

func NewChangeEipBindTypeResponse() (response *ChangeEipBindTypeResponse) {
	response = &ChangeEipBindTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ChangeEipBindType 弹性公网IP（EIP）更换绑定模式。
func (c *Client) ChangeEipBindType(request *ChangeEipBindTypeRequest) (response *ChangeEipBindTypeResponse, err error) {
	response = NewChangeEipBindTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewConfigEipProbeRequest() (request *ConfigEipProbeRequest) {
	request = &ConfigEipProbeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ConfigEipProbe")

	return
}

func NewConfigEipProbeResponse() (response *ConfigEipProbeResponse) {
	response = &ConfigEipProbeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ConfigEipProbe 弹性公网IP（EIP）探测配置。
func (c *Client) ConfigEipProbe(request *ConfigEipProbeRequest) (response *ConfigEipProbeResponse, err error) {
	response = NewConfigEipProbeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewConfigEipEgressIpRequest() (request *ConfigEipEgressIpRequest) {
	request = &ConfigEipEgressIpRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ConfigEipEgressIp")

	return
}

func NewConfigEipEgressIpResponse() (response *ConfigEipEgressIpResponse) {
	response = &ConfigEipEgressIpResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ConfigEipEgressIp 将绑定在网卡上的指定弹性公网IP设置为该网卡的出口IP。
func (c *Client) ConfigEipEgressIp(request *ConfigEipEgressIpRequest) (response *ConfigEipEgressIpResponse, err error) {
	response = NewConfigEipEgressIpResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteEipRequest() (request *DeleteEipRequest) {
	request = &DeleteEipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteEip")

	return
}

func NewDeleteEipResponse() (response *DeleteEipResponse) {
	response = &DeleteEipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteEip 删除指定的弹性公网IP。
func (c *Client) DeleteEip(request *DeleteEipRequest) (response *DeleteEipResponse, err error) {
	response = NewDeleteEipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewEipRequest() (request *RenewEipRequest) {
	request = &RenewEipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewEip")

	return
}

func NewRenewEipResponse() (response *RenewEipResponse) {
	response = &RenewEipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewEip 恢复处于回收状态的弹性公网IP，使其重新可用。
func (c *Client) RenewEip(request *RenewEipRequest) (response *RenewEipResponse, err error) {
	response = NewRenewEipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipTrafficRequest() (request *DescribeEipTrafficRequest) {
	request = &DescribeEipTrafficRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipTraffic")

	return
}

func NewDescribeEipTrafficResponse() (response *DescribeEipTrafficResponse) {
	response = &DescribeEipTrafficResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipTraffic 查询指定弹性公网IP在指定时间段内的流量监控数据，支持按统计粒度（step）聚合，可按出口公网IP过滤。
func (c *Client) DescribeEipTraffic(request *DescribeEipTrafficRequest) (response *DescribeEipTrafficResponse, err error) {
	response = NewDescribeEipTrafficResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipMonitorDataRequest() (request *DescribeEipMonitorDataRequest) {
	request = &DescribeEipMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipMonitorData")

	return
}

func NewDescribeEipMonitorDataResponse() (response *DescribeEipMonitorDataResponse) {
	response = &DescribeEipMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipMonitorData 查询一段时间的弹性公网IP监控指标数据。
func (c *Client) DescribeEipMonitorData(request *DescribeEipMonitorDataRequest) (response *DescribeEipMonitorDataResponse, err error) {
	response = NewDescribeEipMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipBandwidthLimitModeRequest() (request *ModifyEipBandwidthLimitModeRequest) {
	request = &ModifyEipBandwidthLimitModeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipBandwidthLimitMode")

	return
}

func NewModifyEipBandwidthLimitModeResponse() (response *ModifyEipBandwidthLimitModeResponse) {
	response = &ModifyEipBandwidthLimitModeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipBandwidthLimitMode 修改指定弹性公网IP的带宽限速模式。
func (c *Client) ModifyEipBandwidthLimitMode(request *ModifyEipBandwidthLimitModeRequest) (response *ModifyEipBandwidthLimitModeResponse, err error) {
	response = NewModifyEipBandwidthLimitModeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyEipBandwidthRequest() (request *InquiryPriceModifyEipBandwidthRequest) {
	request = &InquiryPriceModifyEipBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyEipBandwidth")

	return
}

func NewInquiryPriceModifyEipBandwidthResponse() (response *InquiryPriceModifyEipBandwidthResponse) {
	response = &InquiryPriceModifyEipBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyEipBandwidth 查询调整EIP带宽后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyEipBandwidth(request *InquiryPriceModifyEipBandwidthRequest) (response *InquiryPriceModifyEipBandwidthResponse, err error) {
	response = NewInquiryPriceModifyEipBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyEipFlowPackageRequest() (request *InquiryPriceModifyEipFlowPackageRequest) {
	request = &InquiryPriceModifyEipFlowPackageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyEipFlowPackage")

	return
}

func NewInquiryPriceModifyEipFlowPackageResponse() (response *InquiryPriceModifyEipFlowPackageResponse) {
	response = &InquiryPriceModifyEipFlowPackageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyEipFlowPackage 查询调整EIP流量包后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyEipFlowPackage(request *InquiryPriceModifyEipFlowPackageRequest) (response *InquiryPriceModifyEipFlowPackageResponse, err error) {
	response = NewInquiryPriceModifyEipFlowPackageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceChangeEipInternetChargeTypeRequest() (request *InquiryPriceChangeEipInternetChargeTypeRequest) {
	request = &InquiryPriceChangeEipInternetChargeTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceChangeEipInternetChargeType")

	return
}

func NewInquiryPriceChangeEipInternetChargeTypeResponse() (response *InquiryPriceChangeEipInternetChargeTypeResponse) {
	response = &InquiryPriceChangeEipInternetChargeTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceChangeEipInternetChargeType 查询变更EIP网络计费模式后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceChangeEipInternetChargeType(request *InquiryPriceChangeEipInternetChargeTypeRequest) (response *InquiryPriceChangeEipInternetChargeTypeResponse, err error) {
	response = NewInquiryPriceChangeEipInternetChargeTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipTrafficPackageRequest() (request *ModifyEipTrafficPackageRequest) {
	request = &ModifyEipTrafficPackageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipTrafficPackage")

	return
}

func NewModifyEipTrafficPackageResponse() (response *ModifyEipTrafficPackageResponse) {
	response = &ModifyEipTrafficPackageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipTrafficPackage 调整弹性公网IP流量包。
func (c *Client) ModifyEipTrafficPackage(request *ModifyEipTrafficPackageRequest) (response *ModifyEipTrafficPackageResponse, err error) {
	response = NewModifyEipTrafficPackageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipBlockThresholdRequest() (request *ModifyEipBlockThresholdRequest) {
	request = &ModifyEipBlockThresholdRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipBlockThreshold")

	return
}

func NewModifyEipBlockThresholdResponse() (response *ModifyEipBlockThresholdResponse) {
	response = &ModifyEipBlockThresholdResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipBlockThreshold 修改弹性公网IP（EIP）的自定义封堵阈值。
func (c *Client) ModifyEipBlockThreshold(request *ModifyEipBlockThresholdRequest) (response *ModifyEipBlockThresholdResponse, err error) {
	response = NewModifyEipBlockThresholdResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipConcurrentConnsMonitorDataRequest() (request *DescribeEipConcurrentConnsMonitorDataRequest) {
	request = &DescribeEipConcurrentConnsMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipConcurrentConnsMonitorData")

	return
}

func NewDescribeEipConcurrentConnsMonitorDataResponse() (response *DescribeEipConcurrentConnsMonitorDataResponse) {
	response = &DescribeEipConcurrentConnsMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipConcurrentConnsMonitorData 查询一段时间的弹性公网IP并发连接数（Concurrent Connections）监控数据；也可传实例ID，查询其名下所有EIP的聚合数据。
func (c *Client) DescribeEipConcurrentConnsMonitorData(request *DescribeEipConcurrentConnsMonitorDataRequest) (response *DescribeEipConcurrentConnsMonitorDataResponse, err error) {
	response = NewDescribeEipConcurrentConnsMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeEipNewConnsMonitorDataRequest() (request *DescribeEipNewConnsMonitorDataRequest) {
	request = &DescribeEipNewConnsMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeEipNewConnsMonitorData")

	return
}

func NewDescribeEipNewConnsMonitorDataResponse() (response *DescribeEipNewConnsMonitorDataResponse) {
	response = &DescribeEipNewConnsMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeEipNewConnsMonitorData 查询一段时间的弹性公网IP每秒新建连接数（CPS，All/In/Out）监控数据；也可传实例ID，查询其名下所有EIP的聚合数据。
func (c *Client) DescribeEipNewConnsMonitorData(request *DescribeEipNewConnsMonitorDataRequest) (response *DescribeEipNewConnsMonitorDataResponse, err error) {
	response = NewDescribeEipNewConnsMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyEipsBlockThresholdRequest() (request *ModifyEipsBlockThresholdRequest) {
	request = &ModifyEipsBlockThresholdRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyEipsBlockThreshold")

	return
}

func NewModifyEipsBlockThresholdResponse() (response *ModifyEipsBlockThresholdResponse) {
	response = &ModifyEipsBlockThresholdResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyEipsBlockThreshold 批量修改多个弹性公网IP（EIP）的自定义封堵阈值，所有EIP使用同一组阈值。
func (c *Client) ModifyEipsBlockThreshold(request *ModifyEipsBlockThresholdRequest) (response *ModifyEipsBlockThresholdResponse, err error) {
	response = NewModifyEipsBlockThresholdResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeRoutesRequest() (request *DescribeRoutesRequest) {
	request = &DescribeRoutesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeRoutes")

	return
}

func NewDescribeRoutesResponse() (response *DescribeRoutesResponse) {
	response = &DescribeRoutesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeRoutes 查询路由列表。用户可以根据ID、名称等信息来搜索Route信息。路由列表包括系统生成的以及用户创建的路由。
func (c *Client) DescribeRoutes(request *DescribeRoutesRequest) (response *DescribeRoutesResponse, err error) {
	response = NewDescribeRoutesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateRouteRequest() (request *CreateRouteRequest) {
	request = &CreateRouteRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateRoute")

	return
}

func NewCreateRouteResponse() (response *CreateRouteResponse) {
	response = &CreateRouteResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateRoute 创建一个自定义路由。
func (c *Client) CreateRoute(request *CreateRouteRequest) (response *CreateRouteResponse, err error) {
	response = NewCreateRouteResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyRouteAttributeRequest() (request *ModifyRouteAttributeRequest) {
	request = &ModifyRouteAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyRouteAttribute")

	return
}

func NewModifyRouteAttributeResponse() (response *ModifyRouteAttributeResponse) {
	response = &ModifyRouteAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyRouteAttribute 修改路由的基本信息，目前只允许修改路由的名称。
func (c *Client) ModifyRouteAttribute(request *ModifyRouteAttributeRequest) (response *ModifyRouteAttributeResponse, err error) {
	response = NewModifyRouteAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteRouteRequest() (request *DeleteRouteRequest) {
	request = &DeleteRouteRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteRoute")

	return
}

func NewDeleteRouteResponse() (response *DeleteRouteResponse) {
	response = &DeleteRouteResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteRoute 删除一条自定义路由。
func (c *Client) DeleteRoute(request *DeleteRouteRequest) (response *DeleteRouteResponse, err error) {
	response = NewDeleteRouteResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCrossRegionBandwidthRegionsRequest() (request *DescribeCrossRegionBandwidthRegionsRequest) {
	request = &DescribeCrossRegionBandwidthRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCrossRegionBandwidthRegions")

	return
}

func NewDescribeCrossRegionBandwidthRegionsResponse() (response *DescribeCrossRegionBandwidthRegionsResponse) {
	response = &DescribeCrossRegionBandwidthRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCrossRegionBandwidthRegions 查询支持售卖VPC跨区域带宽的区域信息。
func (c *Client) DescribeCrossRegionBandwidthRegions(request *DescribeCrossRegionBandwidthRegionsRequest) (response *DescribeCrossRegionBandwidthRegionsResponse, err error) {
	response = NewDescribeCrossRegionBandwidthRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceCreateCrossRegionBandwidthRequest() (request *InquiryPriceCreateCrossRegionBandwidthRequest) {
	request = &InquiryPriceCreateCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceCreateCrossRegionBandwidth")

	return
}

func NewInquiryPriceCreateCrossRegionBandwidthResponse() (response *InquiryPriceCreateCrossRegionBandwidthResponse) {
	response = &InquiryPriceCreateCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceCreateCrossRegionBandwidth 查询创建VPC跨区域带宽的价格。
func (c *Client) InquiryPriceCreateCrossRegionBandwidth(request *InquiryPriceCreateCrossRegionBandwidthRequest) (response *InquiryPriceCreateCrossRegionBandwidthResponse, err error) {
	response = NewInquiryPriceCreateCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateCrossRegionBandwidthRequest() (request *CreateCrossRegionBandwidthRequest) {
	request = &CreateCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateCrossRegionBandwidth")

	return
}

func NewCreateCrossRegionBandwidthResponse() (response *CreateCrossRegionBandwidthResponse) {
	response = &CreateCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateCrossRegionBandwidth 创建VPC跨区域带宽。
func (c *Client) CreateCrossRegionBandwidth(request *CreateCrossRegionBandwidthRequest) (response *CreateCrossRegionBandwidthResponse, err error) {
	response = NewCreateCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCrossRegionBandwidthRequest() (request *DescribeCrossRegionBandwidthRequest) {
	request = &DescribeCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCrossRegionBandwidth")

	return
}

func NewDescribeCrossRegionBandwidthResponse() (response *DescribeCrossRegionBandwidthResponse) {
	response = &DescribeCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCrossRegionBandwidth 查询VPC跨区域带宽列表。
func (c *Client) DescribeCrossRegionBandwidth(request *DescribeCrossRegionBandwidthRequest) (response *DescribeCrossRegionBandwidthResponse, err error) {
	response = NewDescribeCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyCrossRegionBandwidthRequest() (request *InquiryPriceModifyCrossRegionBandwidthRequest) {
	request = &InquiryPriceModifyCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyCrossRegionBandwidth")

	return
}

func NewInquiryPriceModifyCrossRegionBandwidthResponse() (response *InquiryPriceModifyCrossRegionBandwidthResponse) {
	response = &InquiryPriceModifyCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyCrossRegionBandwidth 查询调整VPC跨区域带宽后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyCrossRegionBandwidth(request *InquiryPriceModifyCrossRegionBandwidthRequest) (response *InquiryPriceModifyCrossRegionBandwidthResponse, err error) {
	response = NewInquiryPriceModifyCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyCrossRegionBandwidthAttributeRequest() (request *ModifyCrossRegionBandwidthAttributeRequest) {
	request = &ModifyCrossRegionBandwidthAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyCrossRegionBandwidthAttribute")

	return
}

func NewModifyCrossRegionBandwidthAttributeResponse() (response *ModifyCrossRegionBandwidthAttributeResponse) {
	response = &ModifyCrossRegionBandwidthAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyCrossRegionBandwidthAttribute 修改VPC跨区域带宽属性（名称）。
func (c *Client) ModifyCrossRegionBandwidthAttribute(request *ModifyCrossRegionBandwidthAttributeRequest) (response *ModifyCrossRegionBandwidthAttributeResponse, err error) {
	response = NewModifyCrossRegionBandwidthAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyCrossRegionBandwidthRequest() (request *ModifyCrossRegionBandwidthRequest) {
	request = &ModifyCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyCrossRegionBandwidth")

	return
}

func NewModifyCrossRegionBandwidthResponse() (response *ModifyCrossRegionBandwidthResponse) {
	response = &ModifyCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyCrossRegionBandwidth 调整VPC跨区域带宽。
func (c *Client) ModifyCrossRegionBandwidth(request *ModifyCrossRegionBandwidthRequest) (response *ModifyCrossRegionBandwidthResponse, err error) {
	response = NewModifyCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteCrossRegionBandwidthRequest() (request *DeleteCrossRegionBandwidthRequest) {
	request = &DeleteCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteCrossRegionBandwidth")

	return
}

func NewDeleteCrossRegionBandwidthResponse() (response *DeleteCrossRegionBandwidthResponse) {
	response = &DeleteCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteCrossRegionBandwidth 删除VPC跨区域带宽。
func (c *Client) DeleteCrossRegionBandwidth(request *DeleteCrossRegionBandwidthRequest) (response *DeleteCrossRegionBandwidthResponse, err error) {
	response = NewDeleteCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewCrossRegionBandwidthRequest() (request *RenewCrossRegionBandwidthRequest) {
	request = &RenewCrossRegionBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewCrossRegionBandwidth")

	return
}

func NewRenewCrossRegionBandwidthResponse() (response *RenewCrossRegionBandwidthResponse) {
	response = &RenewCrossRegionBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewCrossRegionBandwidth 恢复VPC跨区域带宽。
func (c *Client) RenewCrossRegionBandwidth(request *RenewCrossRegionBandwidthRequest) (response *RenewCrossRegionBandwidthResponse, err error) {
	response = NewRenewCrossRegionBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeCrossRegionBandwidthMonitorDataRequest() (request *DescribeCrossRegionBandwidthMonitorDataRequest) {
	request = &DescribeCrossRegionBandwidthMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeCrossRegionBandwidthMonitorData")

	return
}

func NewDescribeCrossRegionBandwidthMonitorDataResponse() (response *DescribeCrossRegionBandwidthMonitorDataResponse) {
	response = &DescribeCrossRegionBandwidthMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeCrossRegionBandwidthMonitorData 查询VPC跨区域带宽监控指标数据。
func (c *Client) DescribeCrossRegionBandwidthMonitorData(request *DescribeCrossRegionBandwidthMonitorDataRequest) (response *DescribeCrossRegionBandwidthMonitorDataResponse, err error) {
	response = NewDescribeCrossRegionBandwidthMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDhcpOptionsSetsRequest() (request *DescribeDhcpOptionsSetsRequest) {
	request = &DescribeDhcpOptionsSetsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDhcpOptionsSets")

	return
}

func NewDescribeDhcpOptionsSetsResponse() (response *DescribeDhcpOptionsSetsResponse) {
	response = &DescribeDhcpOptionsSetsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDhcpOptionsSets 查询已创建的DHCP选项集列表。
func (c *Client) DescribeDhcpOptionsSets(request *DescribeDhcpOptionsSetsRequest) (response *DescribeDhcpOptionsSetsResponse, err error) {
	response = NewDescribeDhcpOptionsSetsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateDhcpOptionsSetRequest() (request *CreateDhcpOptionsSetRequest) {
	request = &CreateDhcpOptionsSetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateDhcpOptionsSet")

	return
}

func NewCreateDhcpOptionsSetResponse() (response *CreateDhcpOptionsSetResponse) {
	response = &CreateDhcpOptionsSetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateDhcpOptionsSet 创建DHCP选项集。
func (c *Client) CreateDhcpOptionsSet(request *CreateDhcpOptionsSetRequest) (response *CreateDhcpOptionsSetResponse, err error) {
	response = NewCreateDhcpOptionsSetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyDhcpOptionsSetAttributesRequest() (request *ModifyDhcpOptionsSetAttributesRequest) {
	request = &ModifyDhcpOptionsSetAttributesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyDhcpOptionsSetAttributes")

	return
}

func NewModifyDhcpOptionsSetAttributesResponse() (response *ModifyDhcpOptionsSetAttributesResponse) {
	response = &ModifyDhcpOptionsSetAttributesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyDhcpOptionsSetAttributes 修改DHCP选项集配置信息。
func (c *Client) ModifyDhcpOptionsSetAttributes(request *ModifyDhcpOptionsSetAttributesRequest) (response *ModifyDhcpOptionsSetAttributesResponse, err error) {
	response = NewModifyDhcpOptionsSetAttributesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAttachDhcpOptionsSetToSubnetRequest() (request *AttachDhcpOptionsSetToSubnetRequest) {
	request = &AttachDhcpOptionsSetToSubnetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AttachDhcpOptionsSetToSubnet")

	return
}

func NewAttachDhcpOptionsSetToSubnetResponse() (response *AttachDhcpOptionsSetToSubnetResponse) {
	response = &AttachDhcpOptionsSetToSubnetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AttachDhcpOptionsSetToSubnet 将DHCP选项集关联到一个或多个子网。
func (c *Client) AttachDhcpOptionsSetToSubnet(request *AttachDhcpOptionsSetToSubnetRequest) (response *AttachDhcpOptionsSetToSubnetResponse, err error) {
	response = NewAttachDhcpOptionsSetToSubnetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDetachDhcpOptionsSetFromSubnetRequest() (request *DetachDhcpOptionsSetFromSubnetRequest) {
	request = &DetachDhcpOptionsSetFromSubnetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DetachDhcpOptionsSetFromSubnet")

	return
}

func NewDetachDhcpOptionsSetFromSubnetResponse() (response *DetachDhcpOptionsSetFromSubnetResponse) {
	response = &DetachDhcpOptionsSetFromSubnetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DetachDhcpOptionsSetFromSubnet 将DHCP选项集与一个或多个子网取消关联。
func (c *Client) DetachDhcpOptionsSetFromSubnet(request *DetachDhcpOptionsSetFromSubnetRequest) (response *DetachDhcpOptionsSetFromSubnetResponse, err error) {
	response = NewDetachDhcpOptionsSetFromSubnetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteDhcpOptionsSetRequest() (request *DeleteDhcpOptionsSetRequest) {
	request = &DeleteDhcpOptionsSetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteDhcpOptionsSet")

	return
}

func NewDeleteDhcpOptionsSetResponse() (response *DeleteDhcpOptionsSetResponse) {
	response = &DeleteDhcpOptionsSetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteDhcpOptionsSet 删除DHCP选项集。
func (c *Client) DeleteDhcpOptionsSet(request *DeleteDhcpOptionsSetRequest) (response *DeleteDhcpOptionsSetResponse, err error) {
	response = NewDeleteDhcpOptionsSetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateBorderGatewayRequest() (request *CreateBorderGatewayRequest) {
	request = &CreateBorderGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateBorderGateway")

	return
}

func NewCreateBorderGatewayResponse() (response *CreateBorderGatewayResponse) {
	response = &CreateBorderGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateBorderGateway 在某节点为VPC创建一个边界网关。
func (c *Client) CreateBorderGateway(request *CreateBorderGatewayRequest) (response *CreateBorderGatewayResponse, err error) {
	response = NewCreateBorderGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeBorderGatewaysRequest() (request *DescribeBorderGatewaysRequest) {
	request = &DescribeBorderGatewaysRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeBorderGateways")

	return
}

func NewDescribeBorderGatewaysResponse() (response *DescribeBorderGatewaysResponse) {
	response = &DescribeBorderGatewaysResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeBorderGateways 查询边界网关列表。
func (c *Client) DescribeBorderGateways(request *DescribeBorderGatewaysRequest) (response *DescribeBorderGatewaysResponse, err error) {
	response = NewDescribeBorderGatewaysResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyBorderGatewayAsnRequest() (request *ModifyBorderGatewayAsnRequest) {
	request = &ModifyBorderGatewayAsnRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyBorderGatewayAsn")

	return
}

func NewModifyBorderGatewayAsnResponse() (response *ModifyBorderGatewayAsnResponse) {
	response = &ModifyBorderGatewayAsnResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyBorderGatewayAsn 修改边界网关的ASN。
func (c *Client) ModifyBorderGatewayAsn(request *ModifyBorderGatewayAsnRequest) (response *ModifyBorderGatewayAsnResponse, err error) {
	response = NewModifyBorderGatewayAsnResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyBorderGatewaysAttributeRequest() (request *ModifyBorderGatewaysAttributeRequest) {
	request = &ModifyBorderGatewaysAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyBorderGatewaysAttribute")

	return
}

func NewModifyBorderGatewaysAttributeResponse() (response *ModifyBorderGatewaysAttributeResponse) {
	response = &ModifyBorderGatewaysAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyBorderGatewaysAttribute 修改边界网关的属性，包括名称，路由级别，子网宣告控制等。
func (c *Client) ModifyBorderGatewaysAttribute(request *ModifyBorderGatewaysAttributeRequest) (response *ModifyBorderGatewaysAttributeResponse, err error) {
	response = NewModifyBorderGatewaysAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeAvailableNatsRequest() (request *DescribeAvailableNatsRequest) {
	request = &DescribeAvailableNatsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeAvailableNats")

	return
}

func NewDescribeAvailableNatsResponse() (response *DescribeAvailableNatsResponse) {
	response = &DescribeAvailableNatsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeAvailableNats 查询可绑定边界网关的NAT网关列表。
func (c *Client) DescribeAvailableNats(request *DescribeAvailableNatsRequest) (response *DescribeAvailableNatsResponse, err error) {
	response = NewDescribeAvailableNatsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssignBorderGatewayRequest() (request *AssignBorderGatewayRequest) {
	request = &AssignBorderGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssignBorderGateway")

	return
}

func NewAssignBorderGatewayResponse() (response *AssignBorderGatewayResponse) {
	response = &AssignBorderGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssignBorderGateway 将NAT网关绑定到指定边界网关。
func (c *Client) AssignBorderGateway(request *AssignBorderGatewayRequest) (response *AssignBorderGatewayResponse, err error) {
	response = NewAssignBorderGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassignBorderGatewayRequest() (request *UnassignBorderGatewayRequest) {
	request = &UnassignBorderGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassignBorderGateway")

	return
}

func NewUnassignBorderGatewayResponse() (response *UnassignBorderGatewayResponse) {
	response = &UnassignBorderGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassignBorderGateway 解除指定边界网关（ZBG）与NAT网关的绑定关系，解绑后边界网关将不再为该NAT网关广播路由。
func (c *Client) UnassignBorderGateway(request *UnassignBorderGatewayRequest) (response *UnassignBorderGatewayResponse, err error) {
	response = NewUnassignBorderGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssignBorderGatewayRouteRequest() (request *AssignBorderGatewayRouteRequest) {
	request = &AssignBorderGatewayRouteRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssignBorderGatewayRoute")

	return
}

func NewAssignBorderGatewayRouteResponse() (response *AssignBorderGatewayRouteResponse) {
	response = &AssignBorderGatewayRouteResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssignBorderGatewayRoute 将自定义路由绑定到指定边界网关，即把该路由发布到边界网关。
func (c *Client) AssignBorderGatewayRoute(request *AssignBorderGatewayRouteRequest) (response *AssignBorderGatewayRouteResponse, err error) {
	response = NewAssignBorderGatewayRouteResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassignBorderGatewayRouteRequest() (request *UnassignBorderGatewayRouteRequest) {
	request = &UnassignBorderGatewayRouteRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassignBorderGatewayRoute")

	return
}

func NewUnassignBorderGatewayRouteResponse() (response *UnassignBorderGatewayRouteResponse) {
	response = &UnassignBorderGatewayRouteResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassignBorderGatewayRoute 从边界网关的路由宣告中移除指定的自定义路由。
func (c *Client) UnassignBorderGatewayRoute(request *UnassignBorderGatewayRouteRequest) (response *UnassignBorderGatewayRouteResponse, err error) {
	response = NewUnassignBorderGatewayRouteResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteBorderGatewayRequest() (request *DeleteBorderGatewayRequest) {
	request = &DeleteBorderGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteBorderGateway")

	return
}

func NewDeleteBorderGatewayResponse() (response *DeleteBorderGatewayResponse) {
	response = &DeleteBorderGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteBorderGateway 删除一个指定的边界网关。
func (c *Client) DeleteBorderGateway(request *DeleteBorderGatewayRequest) (response *DeleteBorderGatewayResponse, err error) {
	response = NewDeleteBorderGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeInterconnectBorderGatewayRegionsRequest() (request *DescribeInterconnectBorderGatewayRegionsRequest) {
	request = &DescribeInterconnectBorderGatewayRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeInterconnectBorderGatewayRegions")

	return
}

func NewDescribeInterconnectBorderGatewayRegionsResponse() (response *DescribeInterconnectBorderGatewayRegionsResponse) {
	response = &DescribeInterconnectBorderGatewayRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeInterconnectBorderGatewayRegions 查询当前账号下边界网关可支持互联的节点与数据中心信息。边界网关可绑定CloudRouter以实现VPC的L3互联，本接口返回支持此功能的节点列表，可按节点ID或数据中心进行过滤。
func (c *Client) DescribeInterconnectBorderGatewayRegions(request *DescribeInterconnectBorderGatewayRegionsRequest) (response *DescribeInterconnectBorderGatewayRegionsResponse, err error) {
	response = NewDescribeInterconnectBorderGatewayRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyBorderGatewayInterconnectCidrRequest() (request *ModifyBorderGatewayInterconnectCidrRequest) {
	request = &ModifyBorderGatewayInterconnectCidrRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyBorderGatewayInterconnectCidr")

	return
}

func NewModifyBorderGatewayInterconnectCidrResponse() (response *ModifyBorderGatewayInterconnectCidrResponse) {
	response = &ModifyBorderGatewayInterconnectCidrResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyBorderGatewayInterconnectCidr 修改边界网关的互联IP网段。
func (c *Client) ModifyBorderGatewayInterconnectCidr(request *ModifyBorderGatewayInterconnectCidrRequest) (response *ModifyBorderGatewayInterconnectCidrResponse, err error) {
	response = NewModifyBorderGatewayInterconnectCidrResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeUnmanagedEgressIpsRequest() (request *DescribeUnmanagedEgressIpsRequest) {
	request = &DescribeUnmanagedEgressIpsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeUnmanagedEgressIps")

	return
}

func NewDescribeUnmanagedEgressIpsResponse() (response *DescribeUnmanagedEgressIpsResponse) {
	response = &DescribeUnmanagedEgressIpsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeUnmanagedEgressIps 查询满足条件的非托管出口IP列表，返回IP基础信息及带宽限速模式。
func (c *Client) DescribeUnmanagedEgressIps(request *DescribeUnmanagedEgressIpsRequest) (response *DescribeUnmanagedEgressIpsResponse, err error) {
	response = NewDescribeUnmanagedEgressIpsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyUnmanagedEgressIpBandwidthLimitModeRequest() (request *ModifyUnmanagedEgressIpBandwidthLimitModeRequest) {
	request = &ModifyUnmanagedEgressIpBandwidthLimitModeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyUnmanagedEgressIpBandwidthLimitMode")

	return
}

func NewModifyUnmanagedEgressIpBandwidthLimitModeResponse() (response *ModifyUnmanagedEgressIpBandwidthLimitModeResponse) {
	response = &ModifyUnmanagedEgressIpBandwidthLimitModeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyUnmanagedEgressIpBandwidthLimitMode 修改指定非托管出口IP的带宽限速模式。
func (c *Client) ModifyUnmanagedEgressIpBandwidthLimitMode(request *ModifyUnmanagedEgressIpBandwidthLimitModeRequest) (response *ModifyUnmanagedEgressIpBandwidthLimitModeResponse, err error) {
	response = NewModifyUnmanagedEgressIpBandwidthLimitModeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyUnmanagedEgressIpBandwidthRequest() (request *InquiryPriceModifyUnmanagedEgressIpBandwidthRequest) {
	request = &InquiryPriceModifyUnmanagedEgressIpBandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyUnmanagedEgressIpBandwidth")

	return
}

func NewInquiryPriceModifyUnmanagedEgressIpBandwidthResponse() (response *InquiryPriceModifyUnmanagedEgressIpBandwidthResponse) {
	response = &InquiryPriceModifyUnmanagedEgressIpBandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyUnmanagedEgressIpBandwidth 查询调整非托管出口IP带宽后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyUnmanagedEgressIpBandwidth(request *InquiryPriceModifyUnmanagedEgressIpBandwidthRequest) (response *InquiryPriceModifyUnmanagedEgressIpBandwidthResponse, err error) {
	response = NewInquiryPriceModifyUnmanagedEgressIpBandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest() (request *InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest) {
	request = &InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceChangeUnmanagedEgressIpInternetChargeType")

	return
}

func NewInquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse() (response *InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse) {
	response = &InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceChangeUnmanagedEgressIpInternetChargeType 查询变更非托管出口IP网络计费模式后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceChangeUnmanagedEgressIpInternetChargeType(request *InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest) (response *InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse, err error) {
	response = NewInquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeQosPolicyGroupsRequest() (request *DescribeQosPolicyGroupsRequest) {
	request = &DescribeQosPolicyGroupsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeQosPolicyGroups")

	return
}

func NewDescribeQosPolicyGroupsResponse() (response *DescribeQosPolicyGroupsResponse) {
	response = &DescribeQosPolicyGroupsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeQosPolicyGroups 查询一个或多个QoS策略组的详细信息。
func (c *Client) DescribeQosPolicyGroups(request *DescribeQosPolicyGroupsRequest) (response *DescribeQosPolicyGroupsResponse, err error) {
	response = NewDescribeQosPolicyGroupsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateQosPolicyGroupRequest() (request *CreateQosPolicyGroupRequest) {
	request = &CreateQosPolicyGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateQosPolicyGroup")

	return
}

func NewCreateQosPolicyGroupResponse() (response *CreateQosPolicyGroupResponse) {
	response = &CreateQosPolicyGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateQosPolicyGroup 创建一个QoS策略组，将EIP、IPv6或UNMANAGED出口IP纳入同一策略组实施共享带宽限速。
func (c *Client) CreateQosPolicyGroup(request *CreateQosPolicyGroupRequest) (response *CreateQosPolicyGroupResponse, err error) {
	response = NewCreateQosPolicyGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyQosPolicyGroupRequest() (request *ModifyQosPolicyGroupRequest) {
	request = &ModifyQosPolicyGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyQosPolicyGroup")

	return
}

func NewModifyQosPolicyGroupResponse() (response *ModifyQosPolicyGroupResponse) {
	response = &ModifyQosPolicyGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyQosPolicyGroup 修改QoS策略组的名称或带宽限制。
func (c *Client) ModifyQosPolicyGroup(request *ModifyQosPolicyGroupRequest) (response *ModifyQosPolicyGroupResponse, err error) {
	response = NewModifyQosPolicyGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAddQosPolicyGroupMembersRequest() (request *AddQosPolicyGroupMembersRequest) {
	request = &AddQosPolicyGroupMembersRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AddQosPolicyGroupMembers")

	return
}

func NewAddQosPolicyGroupMembersResponse() (response *AddQosPolicyGroupMembersResponse) {
	response = &AddQosPolicyGroupMembersResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AddQosPolicyGroupMembers 向QoS策略组中添加EIP、IPv6或UNMANAGED出口IP。
func (c *Client) AddQosPolicyGroupMembers(request *AddQosPolicyGroupMembersRequest) (response *AddQosPolicyGroupMembersResponse, err error) {
	response = NewAddQosPolicyGroupMembersResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRemoveQosPolicyGroupMembersRequest() (request *RemoveQosPolicyGroupMembersRequest) {
	request = &RemoveQosPolicyGroupMembersRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RemoveQosPolicyGroupMembers")

	return
}

func NewRemoveQosPolicyGroupMembersResponse() (response *RemoveQosPolicyGroupMembersResponse) {
	response = &RemoveQosPolicyGroupMembersResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RemoveQosPolicyGroupMembers 从QoS策略组中移除成员。
func (c *Client) RemoveQosPolicyGroupMembers(request *RemoveQosPolicyGroupMembersRequest) (response *RemoveQosPolicyGroupMembersResponse, err error) {
	response = NewRemoveQosPolicyGroupMembersResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteQosPolicyGroupRequest() (request *DeleteQosPolicyGroupRequest) {
	request = &DeleteQosPolicyGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteQosPolicyGroup")

	return
}

func NewDeleteQosPolicyGroupResponse() (response *DeleteQosPolicyGroupResponse) {
	response = &DeleteQosPolicyGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteQosPolicyGroup 删除一个QoS策略组。删除前需确保策略组内无成员。
func (c *Client) DeleteQosPolicyGroup(request *DeleteQosPolicyGroupRequest) (response *DeleteQosPolicyGroupResponse, err error) {
	response = NewDeleteQosPolicyGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeQosPolicyGroupTrafficRequest() (request *DescribeQosPolicyGroupTrafficRequest) {
	request = &DescribeQosPolicyGroupTrafficRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeQosPolicyGroupTraffic")

	return
}

func NewDescribeQosPolicyGroupTrafficResponse() (response *DescribeQosPolicyGroupTrafficResponse) {
	response = &DescribeQosPolicyGroupTrafficResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeQosPolicyGroupTraffic 查询QoS策略组的聚合流量监控数据。
func (c *Client) DescribeQosPolicyGroupTraffic(request *DescribeQosPolicyGroupTrafficRequest) (response *DescribeQosPolicyGroupTrafficResponse, err error) {
	response = NewDescribeQosPolicyGroupTrafficResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeVpcsRequest() (request *DescribeVpcsRequest) {
	request = &DescribeVpcsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeVpcs")

	return
}

func NewDescribeVpcsResponse() (response *DescribeVpcsResponse) {
	response = &DescribeVpcsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeVpcs 查询私有网络（VPC）列表，用户可以根据VPC ID、VPC名称等信息筛选。
func (c *Client) DescribeVpcs(request *DescribeVpcsRequest) (response *DescribeVpcsResponse, err error) {
	response = NewDescribeVpcsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateVpcRequest() (request *CreateVpcRequest) {
	request = &CreateVpcRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateVpc")

	return
}

func NewCreateVpcResponse() (response *CreateVpcResponse) {
	response = &CreateVpcResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateVpc 创建全球VPC。
func (c *Client) CreateVpc(request *CreateVpcRequest) (response *CreateVpcResponse, err error) {
	response = NewCreateVpcResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyVpcAttributeRequest() (request *ModifyVpcAttributeRequest) {
	request = &ModifyVpcAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyVpcAttribute")

	return
}

func NewModifyVpcAttributeResponse() (response *ModifyVpcAttributeResponse) {
	response = &ModifyVpcAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyVpcAttribute 修改私有网络（VPC）的相关属性。
func (c *Client) ModifyVpcAttribute(request *ModifyVpcAttributeRequest) (response *ModifyVpcAttributeResponse, err error) {
	response = NewModifyVpcAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyVpcsAttributeRequest() (request *ModifyVpcsAttributeRequest) {
	request = &ModifyVpcsAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyVpcsAttribute")

	return
}

func NewModifyVpcsAttributeResponse() (response *ModifyVpcsAttributeResponse) {
	response = &ModifyVpcsAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyVpcsAttribute 修改一个或多个VPC的属性。该接口只支持修改VPC的名称。
func (c *Client) ModifyVpcsAttribute(request *ModifyVpcsAttributeRequest) (response *ModifyVpcsAttributeResponse, err error) {
	response = NewModifyVpcsAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteVpcRequest() (request *DeleteVpcRequest) {
	request = &DeleteVpcRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteVpc")

	return
}

func NewDeleteVpcResponse() (response *DeleteVpcResponse) {
	response = &DeleteVpcResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteVpc 删除指定的VPC。
func (c *Client) DeleteVpc(request *DeleteVpcRequest) (response *DeleteVpcResponse, err error) {
	response = NewDeleteVpcResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeSubnetRegionsRequest() (request *DescribeSubnetRegionsRequest) {
	request = &DescribeSubnetRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeSubnetRegions")

	return
}

func NewDescribeSubnetRegionsResponse() (response *DescribeSubnetRegionsResponse) {
	response = &DescribeSubnetRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeSubnetRegions 查询支持创建子网的节点，以及各节点是否支持IPv6。
func (c *Client) DescribeSubnetRegions(request *DescribeSubnetRegionsRequest) (response *DescribeSubnetRegionsResponse, err error) {
	response = NewDescribeSubnetRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeSubnetsRequest() (request *DescribeSubnetsRequest) {
	request = &DescribeSubnetsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeSubnets")

	return
}

func NewDescribeSubnetsResponse() (response *DescribeSubnetsResponse) {
	response = &DescribeSubnetsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeSubnets 查询子网列表信息。可以根据子网ID、名称等信息筛选子网。
func (c *Client) DescribeSubnets(request *DescribeSubnetsRequest) (response *DescribeSubnetsResponse, err error) {
	response = NewDescribeSubnetsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateSubnetRequest() (request *CreateSubnetRequest) {
	request = &CreateSubnetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateSubnet")

	return
}

func NewCreateSubnetResponse() (response *CreateSubnetResponse) {
	response = &CreateSubnetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateSubnet 创建子网。
func (c *Client) CreateSubnet(request *CreateSubnetRequest) (response *CreateSubnetResponse, err error) {
	response = NewCreateSubnetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySubnetAttributeRequest() (request *ModifySubnetAttributeRequest) {
	request = &ModifySubnetAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySubnetAttribute")

	return
}

func NewModifySubnetAttributeResponse() (response *ModifySubnetAttributeResponse) {
	response = &ModifySubnetAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySubnetAttribute 修改子网属性。包括名称，CIDR等。
func (c *Client) ModifySubnetAttribute(request *ModifySubnetAttributeRequest) (response *ModifySubnetAttributeResponse, err error) {
	response = NewModifySubnetAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySubnetsAttributeRequest() (request *ModifySubnetsAttributeRequest) {
	request = &ModifySubnetsAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySubnetsAttribute")

	return
}

func NewModifySubnetsAttributeResponse() (response *ModifySubnetsAttributeResponse) {
	response = &ModifySubnetsAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySubnetsAttribute 批量修改子网的属性。
func (c *Client) ModifySubnetsAttribute(request *ModifySubnetsAttributeRequest) (response *ModifySubnetsAttributeResponse, err error) {
	response = NewModifySubnetsAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySubnetStackTypeRequest() (request *ModifySubnetStackTypeRequest) {
	request = &ModifySubnetStackTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySubnetStackType")

	return
}

func NewModifySubnetStackTypeResponse() (response *ModifySubnetStackTypeResponse) {
	response = &ModifySubnetStackTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySubnetStackType 修改指定子网的IP地址堆栈类型（IPv4 / IPv4_IPv6 / IPv6）。变更为双栈或纯IPv6时须配置IPv6类型及对应的CIDR地址块。
func (c *Client) ModifySubnetStackType(request *ModifySubnetStackTypeRequest) (response *ModifySubnetStackTypeResponse, err error) {
	response = NewModifySubnetStackTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteSubnetRequest() (request *DeleteSubnetRequest) {
	request = &DeleteSubnetRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteSubnet")

	return
}

func NewDeleteSubnetResponse() (response *DeleteSubnetResponse) {
	response = &DeleteSubnetResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteSubnet 删除一个子网。
func (c *Client) DeleteSubnet(request *DeleteSubnetRequest) (response *DeleteSubnetResponse, err error) {
	response = NewDeleteSubnetResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateSubnetsRequest() (request *CreateSubnetsRequest) {
	request = &CreateSubnetsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateSubnets")

	return
}

func NewCreateSubnetsResponse() (response *CreateSubnetsResponse) {
	response = &CreateSubnetsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateSubnets 在同一个VPC下批量创建多个子网。
func (c *Client) CreateSubnets(request *CreateSubnetsRequest) (response *CreateSubnetsResponse, err error) {
	response = NewCreateSubnetsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteSubnetsRequest() (request *DeleteSubnetsRequest) {
	request = &DeleteSubnetsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteSubnets")

	return
}

func NewDeleteSubnetsResponse() (response *DeleteSubnetsResponse) {
	response = &DeleteSubnetsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteSubnets 删除一个或多个子网。
func (c *Client) DeleteSubnets(request *DeleteSubnetsRequest) (response *DeleteSubnetsResponse, err error) {
	response = NewDeleteSubnetsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssociateVpcCidrBlockRequest() (request *AssociateVpcCidrBlockRequest) {
	request = &AssociateVpcCidrBlockRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssociateVpcCidrBlock")

	return
}

func NewAssociateVpcCidrBlockResponse() (response *AssociateVpcCidrBlockResponse) {
	response = &AssociateVpcCidrBlockResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssociateVpcCidrBlock 为指定VPC添加一个附属IPv4网段。
func (c *Client) AssociateVpcCidrBlock(request *AssociateVpcCidrBlockRequest) (response *AssociateVpcCidrBlockResponse, err error) {
	response = NewAssociateVpcCidrBlockResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassociateVpcCidrBlockRequest() (request *UnassociateVpcCidrBlockRequest) {
	request = &UnassociateVpcCidrBlockRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassociateVpcCidrBlock")

	return
}

func NewUnassociateVpcCidrBlockResponse() (response *UnassociateVpcCidrBlockResponse) {
	response = &UnassociateVpcCidrBlockResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassociateVpcCidrBlock 移除指定VPC的一个附属IPv4网段。
func (c *Client) UnassociateVpcCidrBlock(request *UnassociateVpcCidrBlockRequest) (response *UnassociateVpcCidrBlockResponse, err error) {
	response = NewUnassociateVpcCidrBlockResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssociateSubnetIpv6CidrBlocksRequest() (request *AssociateSubnetIpv6CidrBlocksRequest) {
	request = &AssociateSubnetIpv6CidrBlocksRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssociateSubnetIpv6CidrBlocks")

	return
}

func NewAssociateSubnetIpv6CidrBlocksResponse() (response *AssociateSubnetIpv6CidrBlocksResponse) {
	response = &AssociateSubnetIpv6CidrBlocksResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssociateSubnetIpv6CidrBlocks 为公网IPv6子网添加一个或多个IPv6网段。
func (c *Client) AssociateSubnetIpv6CidrBlocks(request *AssociateSubnetIpv6CidrBlocksRequest) (response *AssociateSubnetIpv6CidrBlocksResponse, err error) {
	response = NewAssociateSubnetIpv6CidrBlocksResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassociateSubnetIpv6CidrBlockRequest() (request *UnassociateSubnetIpv6CidrBlockRequest) {
	request = &UnassociateSubnetIpv6CidrBlockRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassociateSubnetIpv6CidrBlock")

	return
}

func NewUnassociateSubnetIpv6CidrBlockResponse() (response *UnassociateSubnetIpv6CidrBlockResponse) {
	response = &UnassociateSubnetIpv6CidrBlockResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassociateSubnetIpv6CidrBlock 释放子网的一个IPv6网段。
func (c *Client) UnassociateSubnetIpv6CidrBlock(request *UnassociateSubnetIpv6CidrBlockRequest) (response *UnassociateSubnetIpv6CidrBlockResponse, err error) {
	response = NewUnassociateSubnetIpv6CidrBlockResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNatGatewayRegionsRequest() (request *DescribeNatGatewayRegionsRequest) {
	request = &DescribeNatGatewayRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNatGatewayRegions")

	return
}

func NewDescribeNatGatewayRegionsResponse() (response *DescribeNatGatewayRegionsResponse) {
	response = &DescribeNatGatewayRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNatGatewayRegions 查询支持售卖NAT网关的区域信息。
func (c *Client) DescribeNatGatewayRegions(request *DescribeNatGatewayRegionsRequest) (response *DescribeNatGatewayRegionsResponse, err error) {
	response = NewDescribeNatGatewayRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeAvailableBorderGatewayRequest() (request *DescribeAvailableBorderGatewayRequest) {
	request = &DescribeAvailableBorderGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeAvailableBorderGateway")

	return
}

func NewDescribeAvailableBorderGatewayResponse() (response *DescribeAvailableBorderGatewayResponse) {
	response = &DescribeAvailableBorderGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeAvailableBorderGateway 查询可绑定NAT网关的边界网关列表。
func (c *Client) DescribeAvailableBorderGateway(request *DescribeAvailableBorderGatewayRequest) (response *DescribeAvailableBorderGatewayResponse, err error) {
	response = NewDescribeAvailableBorderGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceCreateNatGatewayRequest() (request *InquiryPriceCreateNatGatewayRequest) {
	request = &InquiryPriceCreateNatGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceCreateNatGateway")

	return
}

func NewInquiryPriceCreateNatGatewayResponse() (response *InquiryPriceCreateNatGatewayResponse) {
	response = &InquiryPriceCreateNatGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceCreateNatGateway 查询创建NAT网关的价格。
func (c *Client) InquiryPriceCreateNatGateway(request *InquiryPriceCreateNatGatewayRequest) (response *InquiryPriceCreateNatGatewayResponse, err error) {
	response = NewInquiryPriceCreateNatGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateNatGatewayRequest() (request *CreateNatGatewayRequest) {
	request = &CreateNatGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateNatGateway")

	return
}

func NewCreateNatGatewayResponse() (response *CreateNatGatewayResponse) {
	response = &CreateNatGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateNatGateway 创建NAT网关。
func (c *Client) CreateNatGateway(request *CreateNatGatewayRequest) (response *CreateNatGatewayResponse, err error) {
	response = NewCreateNatGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNatGatewaysRequest() (request *DescribeNatGatewaysRequest) {
	request = &DescribeNatGatewaysRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNatGateways")

	return
}

func NewDescribeNatGatewaysResponse() (response *DescribeNatGatewaysResponse) {
	response = &DescribeNatGatewaysResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNatGateways 查询一个或多个NAT网关的详细信息。
func (c *Client) DescribeNatGateways(request *DescribeNatGatewaysRequest) (response *DescribeNatGatewaysResponse, err error) {
	response = NewDescribeNatGatewaysResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNatGatewayDetailRequest() (request *DescribeNatGatewayDetailRequest) {
	request = &DescribeNatGatewayDetailRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNatGatewayDetail")

	return
}

func NewDescribeNatGatewayDetailResponse() (response *DescribeNatGatewayDetailResponse) {
	response = &DescribeNatGatewayDetailResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNatGatewayDetail 查询指定NAT网关的详情，包含其DNAT与SNAT规则。
func (c *Client) DescribeNatGatewayDetail(request *DescribeNatGatewayDetailRequest) (response *DescribeNatGatewayDetailResponse, err error) {
	response = NewDescribeNatGatewayDetailResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyNatGatewayAttributeRequest() (request *ModifyNatGatewayAttributeRequest) {
	request = &ModifyNatGatewayAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyNatGatewayAttribute")

	return
}

func NewModifyNatGatewayAttributeResponse() (response *ModifyNatGatewayAttributeResponse) {
	response = &ModifyNatGatewayAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyNatGatewayAttribute 修改指定NAT网关的名称、关联子网、ICMP回应及安全组配置。
func (c *Client) ModifyNatGatewayAttribute(request *ModifyNatGatewayAttributeRequest) (response *ModifyNatGatewayAttributeResponse, err error) {
	response = NewModifyNatGatewayAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRenewNatGatewayRequest() (request *RenewNatGatewayRequest) {
	request = &RenewNatGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RenewNatGateway")

	return
}

func NewRenewNatGatewayResponse() (response *RenewNatGatewayResponse) {
	response = &RenewNatGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RenewNatGateway 续费一个指定的NAT网关。
func (c *Client) RenewNatGateway(request *RenewNatGatewayRequest) (response *RenewNatGatewayResponse, err error) {
	response = NewRenewNatGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteNatGatewayRequest() (request *DeleteNatGatewayRequest) {
	request = &DeleteNatGatewayRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteNatGateway")

	return
}

func NewDeleteNatGatewayResponse() (response *DeleteNatGatewayResponse) {
	response = &DeleteNatGatewayResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteNatGateway 删除一个指定的NAT网关。
func (c *Client) DeleteNatGateway(request *DeleteNatGatewayRequest) (response *DeleteNatGatewayResponse, err error) {
	response = NewDeleteNatGatewayResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateSnatEntryRequest() (request *CreateSnatEntryRequest) {
	request = &CreateSnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateSnatEntry")

	return
}

func NewCreateSnatEntryResponse() (response *CreateSnatEntryResponse) {
	response = &CreateSnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateSnatEntry 创建SNAT规则。
func (c *Client) CreateSnatEntry(request *CreateSnatEntryRequest) (response *CreateSnatEntryResponse, err error) {
	response = NewCreateSnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySnatEntryRequest() (request *ModifySnatEntryRequest) {
	request = &ModifySnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySnatEntry")

	return
}

func NewModifySnatEntryResponse() (response *ModifySnatEntryResponse) {
	response = &ModifySnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySnatEntry 修改SNAT规则。
func (c *Client) ModifySnatEntry(request *ModifySnatEntryRequest) (response *ModifySnatEntryResponse, err error) {
	response = NewModifySnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteSnatEntryRequest() (request *DeleteSnatEntryRequest) {
	request = &DeleteSnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteSnatEntry")

	return
}

func NewDeleteSnatEntryResponse() (response *DeleteSnatEntryResponse) {
	response = &DeleteSnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteSnatEntry 删除SNAT规则。
func (c *Client) DeleteSnatEntry(request *DeleteSnatEntryRequest) (response *DeleteSnatEntryResponse, err error) {
	response = NewDeleteSnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateDnatEntryRequest() (request *CreateDnatEntryRequest) {
	request = &CreateDnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateDnatEntry")

	return
}

func NewCreateDnatEntryResponse() (response *CreateDnatEntryResponse) {
	response = &CreateDnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateDnatEntry 创建DNAT规则。
func (c *Client) CreateDnatEntry(request *CreateDnatEntryRequest) (response *CreateDnatEntryResponse, err error) {
	response = NewCreateDnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyDnatEntryRequest() (request *ModifyDnatEntryRequest) {
	request = &ModifyDnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyDnatEntry")

	return
}

func NewModifyDnatEntryResponse() (response *ModifyDnatEntryResponse) {
	response = &ModifyDnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyDnatEntry 修改DNAT规则。
func (c *Client) ModifyDnatEntry(request *ModifyDnatEntryRequest) (response *ModifyDnatEntryResponse, err error) {
	response = NewModifyDnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteDnatEntryRequest() (request *DeleteDnatEntryRequest) {
	request = &DeleteDnatEntryRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteDnatEntry")

	return
}

func NewDeleteDnatEntryResponse() (response *DeleteDnatEntryResponse) {
	response = &DeleteDnatEntryResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteDnatEntry 删除DNAT规则。
func (c *Client) DeleteDnatEntry(request *DeleteDnatEntryRequest) (response *DeleteDnatEntryResponse, err error) {
	response = NewDeleteDnatEntryResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNatGatewayNewConnsMonitorDataRequest() (request *DescribeNatGatewayNewConnsMonitorDataRequest) {
	request = &DescribeNatGatewayNewConnsMonitorDataRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNatGatewayNewConnsMonitorData")

	return
}

func NewDescribeNatGatewayNewConnsMonitorDataResponse() (response *DescribeNatGatewayNewConnsMonitorDataResponse) {
	response = &DescribeNatGatewayNewConnsMonitorDataResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNatGatewayNewConnsMonitorData 查询一段时间的NAT网关每秒新建连接数（CPS，All/In/Out）监控数据。
func (c *Client) DescribeNatGatewayNewConnsMonitorData(request *DescribeNatGatewayNewConnsMonitorDataRequest) (response *DescribeNatGatewayNewConnsMonitorDataResponse, err error) {
	response = NewDescribeNatGatewayNewConnsMonitorDataResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreatePolicyRequest() (request *CreatePolicyRequest) {
	request = &CreatePolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreatePolicy")

	return
}

func NewCreatePolicyResponse() (response *CreatePolicyResponse) {
	response = &CreatePolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreatePolicy 创建一个DDoS防护策略。
func (c *Client) CreatePolicy(request *CreatePolicyRequest) (response *CreatePolicyResponse, err error) {
	response = NewCreatePolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribePolicysRequest() (request *DescribePolicysRequest) {
	request = &DescribePolicysRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribePolicys")

	return
}

func NewDescribePolicysResponse() (response *DescribePolicysResponse) {
	response = &DescribePolicysResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribePolicys 查询账户下的DDoS防护策略信息，支持按策略ID、策略名称筛选，支持标签过滤和分页查询。
func (c *Client) DescribePolicys(request *DescribePolicysRequest) (response *DescribePolicysResponse, err error) {
	response = NewDescribePolicysResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribePolicyDetailRequest() (request *DescribePolicyDetailRequest) {
	request = &DescribePolicyDetailRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribePolicyDetail")

	return
}

func NewDescribePolicyDetailResponse() (response *DescribePolicyDetailResponse) {
	response = &DescribePolicyDetailResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribePolicyDetail 查询指定DDoS防护策略的详细配置，包括黑白名单、封禁协议、区域封禁、特征过滤及流量控制规则等。
func (c *Client) DescribePolicyDetail(request *DescribePolicyDetailRequest) (response *DescribePolicyDetailResponse, err error) {
	response = NewDescribePolicyDetailResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyPolicyRequest() (request *ModifyPolicyRequest) {
	request = &ModifyPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyPolicy")

	return
}

func NewModifyPolicyResponse() (response *ModifyPolicyResponse) {
	response = &ModifyPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyPolicy 修改指定DDoS防护策略的配置，包括策略名称、IP黑白名单、封禁协议、区域封禁、特征过滤及流量控制规则。
func (c *Client) ModifyPolicy(request *ModifyPolicyRequest) (response *ModifyPolicyResponse, err error) {
	response = NewModifyPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAttachToPolicyRequest() (request *AttachToPolicyRequest) {
	request = &AttachToPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AttachToPolicy")

	return
}

func NewAttachToPolicyResponse() (response *AttachToPolicyResponse) {
	response = &AttachToPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AttachToPolicy 将一个或多个IP添加到指定DDoS防护策略的防护对象中。
func (c *Client) AttachToPolicy(request *AttachToPolicyRequest) (response *AttachToPolicyResponse, err error) {
	response = NewAttachToPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDetachFromPolicyRequest() (request *DetachFromPolicyRequest) {
	request = &DetachFromPolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DetachFromPolicy")

	return
}

func NewDetachFromPolicyResponse() (response *DetachFromPolicyResponse) {
	response = &DetachFromPolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DetachFromPolicy 将一个或多个IP从指定DDoS防护策略的防护对象中移除。
func (c *Client) DetachFromPolicy(request *DetachFromPolicyRequest) (response *DetachFromPolicyResponse, err error) {
	response = NewDetachFromPolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribePolicyRegionsRequest() (request *DescribePolicyRegionsRequest) {
	request = &DescribePolicyRegionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribePolicyRegions")

	return
}

func NewDescribePolicyRegionsResponse() (response *DescribePolicyRegionsResponse) {
	response = &DescribePolicyRegionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribePolicyRegions 查询DDoS防护策略中区域封禁功能支持的可选地区列表，用于配置防护策略`blockRegions`参数前的参考。
func (c *Client) DescribePolicyRegions(request *DescribePolicyRegionsRequest) (response *DescribePolicyRegionsResponse, err error) {
	response = NewDescribePolicyRegionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeReflectUdpPortOptionsRequest() (request *DescribeReflectUdpPortOptionsRequest) {
	request = &DescribeReflectUdpPortOptionsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeReflectUdpPortOptions")

	return
}

func NewDescribeReflectUdpPortOptionsResponse() (response *DescribeReflectUdpPortOptionsResponse) {
	response = &DescribeReflectUdpPortOptionsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeReflectUdpPortOptions 查询DDoS防护策略中UDP反射攻击防护功能的默认封禁源端口列表，用于配置防护策略`reflectUdpPort`参数前的参考。
func (c *Client) DescribeReflectUdpPortOptions(request *DescribeReflectUdpPortOptionsRequest) (response *DescribeReflectUdpPortOptionsResponse, err error) {
	response = NewDescribeReflectUdpPortOptionsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeletePolicyRequest() (request *DeletePolicyRequest) {
	request = &DeletePolicyRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeletePolicy")

	return
}

func NewDeletePolicyResponse() (response *DeletePolicyResponse) {
	response = &DeletePolicyResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeletePolicy 删除指定的DDoS防护策略。
func (c *Client) DeletePolicy(request *DeletePolicyRequest) (response *DeletePolicyResponse, err error) {
	response = NewDeletePolicyResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDDosEventDetailRequest() (request *DescribeDDosEventDetailRequest) {
	request = &DescribeDDosEventDetailRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDDosEventDetail")

	return
}

func NewDescribeDDosEventDetailResponse() (response *DescribeDDosEventDetailResponse) {
	response = &DescribeDDosEventDetailResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDDosEventDetail 查询指定DDoS攻击事件的详细信息。
func (c *Client) DescribeDDosEventDetail(request *DescribeDDosEventDetailRequest) (response *DescribeDDosEventDetailResponse, err error) {
	response = NewDescribeDDosEventDetailResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeDDosAllEventListRequest() (request *DescribeDDosAllEventListRequest) {
	request = &DescribeDDosAllEventListRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeDDosAllEventList")

	return
}

func NewDescribeDDosAllEventListResponse() (response *DescribeDDosAllEventListResponse) {
	response = &DescribeDDosAllEventListResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeDDosAllEventList 查询DDoS攻击事件列表。
func (c *Client) DescribeDDosAllEventList(request *DescribeDDosAllEventListRequest) (response *DescribeDDosAllEventListResponse, err error) {
	response = NewDescribeDDosAllEventListResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeSecurityGroupsRequest() (request *DescribeSecurityGroupsRequest) {
	request = &DescribeSecurityGroupsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeSecurityGroups")

	return
}

func NewDescribeSecurityGroupsResponse() (response *DescribeSecurityGroupsResponse) {
	response = &DescribeSecurityGroupsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeSecurityGroups 查询账户下的安全组信息，支持按安全组ID、名称或是否为默认安全组进行筛选，支持分页查询。
func (c *Client) DescribeSecurityGroups(request *DescribeSecurityGroupsRequest) (response *DescribeSecurityGroupsResponse, err error) {
	response = NewDescribeSecurityGroupsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateSecurityGroupRequest() (request *CreateSecurityGroupRequest) {
	request = &CreateSecurityGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateSecurityGroup")

	return
}

func NewCreateSecurityGroupResponse() (response *CreateSecurityGroupResponse) {
	response = &CreateSecurityGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateSecurityGroup 创建一个安全组。
func (c *Client) CreateSecurityGroup(request *CreateSecurityGroupRequest) (response *CreateSecurityGroupResponse, err error) {
	response = NewCreateSecurityGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifySecurityGroupsAttributeRequest() (request *ModifySecurityGroupsAttributeRequest) {
	request = &ModifySecurityGroupsAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifySecurityGroupsAttribute")

	return
}

func NewModifySecurityGroupsAttributeResponse() (response *ModifySecurityGroupsAttributeResponse) {
	response = &ModifySecurityGroupsAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifySecurityGroupsAttribute 修改安全组的属性（目前只支持修改安全组的名称）。
func (c *Client) ModifySecurityGroupsAttribute(request *ModifySecurityGroupsAttributeRequest) (response *ModifySecurityGroupsAttributeResponse, err error) {
	response = NewModifySecurityGroupsAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteSecurityGroupRequest() (request *DeleteSecurityGroupRequest) {
	request = &DeleteSecurityGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteSecurityGroup")

	return
}

func NewDeleteSecurityGroupResponse() (response *DeleteSecurityGroupResponse) {
	response = &DeleteSecurityGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteSecurityGroup 删除一个安全组。
func (c *Client) DeleteSecurityGroup(request *DeleteSecurityGroupRequest) (response *DeleteSecurityGroupResponse, err error) {
	response = NewDeleteSecurityGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeSecurityGroupRuleRequest() (request *DescribeSecurityGroupRuleRequest) {
	request = &DescribeSecurityGroupRuleRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeSecurityGroupRule")

	return
}

func NewDescribeSecurityGroupRuleResponse() (response *DescribeSecurityGroupRuleResponse) {
	response = &DescribeSecurityGroupRuleResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeSecurityGroupRule 查询指定安全组内的规则。
func (c *Client) DescribeSecurityGroupRule(request *DescribeSecurityGroupRuleRequest) (response *DescribeSecurityGroupRuleResponse, err error) {
	response = NewDescribeSecurityGroupRuleResponse()
	err = c.ApiCall(request, response)
	return
}

func NewConfigureSecurityGroupRulesRequest() (request *ConfigureSecurityGroupRulesRequest) {
	request = &ConfigureSecurityGroupRulesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ConfigureSecurityGroupRules")

	return
}

func NewConfigureSecurityGroupRulesResponse() (response *ConfigureSecurityGroupRulesResponse) {
	response = &ConfigureSecurityGroupRulesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ConfigureSecurityGroupRules 配置安全组规则。
func (c *Client) ConfigureSecurityGroupRules(request *ConfigureSecurityGroupRulesRequest) (response *ConfigureSecurityGroupRulesResponse, err error) {
	response = NewConfigureSecurityGroupRulesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssignSecurityGroupVpcRequest() (request *AssignSecurityGroupVpcRequest) {
	request = &AssignSecurityGroupVpcRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssignSecurityGroupVpc")

	return
}

func NewAssignSecurityGroupVpcResponse() (response *AssignSecurityGroupVpcResponse) {
	response = &AssignSecurityGroupVpcResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssignSecurityGroupVpc 为指定VPC更换绑定的安全组。
func (c *Client) AssignSecurityGroupVpc(request *AssignSecurityGroupVpcRequest) (response *AssignSecurityGroupVpcResponse, err error) {
	response = NewAssignSecurityGroupVpcResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnAssignSecurityGroupVpcRequest() (request *UnAssignSecurityGroupVpcRequest) {
	request = &UnAssignSecurityGroupVpcRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnAssignSecurityGroupVpc")

	return
}

func NewUnAssignSecurityGroupVpcResponse() (response *UnAssignSecurityGroupVpcResponse) {
	response = &UnAssignSecurityGroupVpcResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnAssignSecurityGroupVpc 解除指定VPC与安全组的绑定关系。
func (c *Client) UnAssignSecurityGroupVpc(request *UnAssignSecurityGroupVpcRequest) (response *UnAssignSecurityGroupVpcResponse, err error) {
	response = NewUnAssignSecurityGroupVpcResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreatePlacementGroupRequest() (request *CreatePlacementGroupRequest) {
	request = &CreatePlacementGroupRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreatePlacementGroup")

	return
}

func NewCreatePlacementGroupResponse() (response *CreatePlacementGroupResponse) {
	response = &CreatePlacementGroupResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreatePlacementGroup 创建一个置放组。
func (c *Client) CreatePlacementGroup(request *CreatePlacementGroupRequest) (response *CreatePlacementGroupResponse, err error) {
	response = NewCreatePlacementGroupResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyPlacementGroupAttributesRequest() (request *ModifyPlacementGroupAttributesRequest) {
	request = &ModifyPlacementGroupAttributesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyPlacementGroupAttributes")

	return
}

func NewModifyPlacementGroupAttributesResponse() (response *ModifyPlacementGroupAttributesResponse) {
	response = &ModifyPlacementGroupAttributesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyPlacementGroupAttributes 修改置放组的名称、分区数、亲和度等属性。
func (c *Client) ModifyPlacementGroupAttributes(request *ModifyPlacementGroupAttributesRequest) (response *ModifyPlacementGroupAttributesResponse, err error) {
	response = NewModifyPlacementGroupAttributesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribePlacementGroupsRequest() (request *DescribePlacementGroupsRequest) {
	request = &DescribePlacementGroupsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribePlacementGroups")

	return
}

func NewDescribePlacementGroupsResponse() (response *DescribePlacementGroupsResponse) {
	response = &DescribePlacementGroupsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribePlacementGroups 查询一个或多个置放组的信息。用户可以根据置放组ID、名称或可用区等条件来查询置放组的详细信息。
func (c *Client) DescribePlacementGroups(request *DescribePlacementGroupsRequest) (response *DescribePlacementGroupsResponse, err error) {
	response = NewDescribePlacementGroupsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeletePlacementGroupsRequest() (request *DeletePlacementGroupsRequest) {
	request = &DeletePlacementGroupsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeletePlacementGroups")

	return
}

func NewDeletePlacementGroupsResponse() (response *DeletePlacementGroupsResponse) {
	response = &DeletePlacementGroupsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeletePlacementGroups 删除一个或多个置放组。删除后置放组内所有实例解除放置策略约束。
func (c *Client) DeletePlacementGroups(request *DeletePlacementGroupsRequest) (response *DeletePlacementGroupsResponse, err error) {
	response = NewDeletePlacementGroupsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyInstancePlacementRequest() (request *ModifyInstancePlacementRequest) {
	request = &ModifyInstancePlacementRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyInstancePlacement")

	return
}

func NewModifyInstancePlacementResponse() (response *ModifyInstancePlacementResponse) {
	response = &ModifyInstancePlacementResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyInstancePlacement 将实例加入置放组、从一个置放组迁移到另一个、或从置放组移除。
func (c *Client) ModifyInstancePlacement(request *ModifyInstancePlacementRequest) (response *ModifyInstancePlacementResponse, err error) {
	response = NewModifyInstancePlacementResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateHaVipRequest() (request *CreateHaVipRequest) {
	request = &CreateHaVipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateHaVip")

	return
}

func NewCreateHaVipResponse() (response *CreateHaVipResponse) {
	response = &CreateHaVipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateHaVip 创建一个高可用虚拟IP。
func (c *Client) CreateHaVip(request *CreateHaVipRequest) (response *CreateHaVipResponse, err error) {
	response = NewCreateHaVipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeHaVipsRequest() (request *DescribeHaVipsRequest) {
	request = &DescribeHaVipsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeHaVips")

	return
}

func NewDescribeHaVipsResponse() (response *DescribeHaVipsResponse) {
	response = &DescribeHaVipsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeHaVips 查询一个或多个高可用虚拟IP的详细信息。
func (c *Client) DescribeHaVips(request *DescribeHaVipsRequest) (response *DescribeHaVipsResponse, err error) {
	response = NewDescribeHaVipsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyHaVipAttributeRequest() (request *ModifyHaVipAttributeRequest) {
	request = &ModifyHaVipAttributeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyHaVipAttribute")

	return
}

func NewModifyHaVipAttributeResponse() (response *ModifyHaVipAttributeResponse) {
	response = &ModifyHaVipAttributeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyHaVipAttribute 修改高可用虚拟IP的名称或绑定的安全组。
func (c *Client) ModifyHaVipAttribute(request *ModifyHaVipAttributeRequest) (response *ModifyHaVipAttributeResponse, err error) {
	response = NewModifyHaVipAttributeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteHaVipRequest() (request *DeleteHaVipRequest) {
	request = &DeleteHaVipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteHaVip")

	return
}

func NewDeleteHaVipResponse() (response *DeleteHaVipResponse) {
	response = &DeleteHaVipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteHaVip 删除高可用虚拟IP。
func (c *Client) DeleteHaVip(request *DeleteHaVipRequest) (response *DeleteHaVipResponse, err error) {
	response = NewDeleteHaVipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssociateHaVipRequest() (request *AssociateHaVipRequest) {
	request = &AssociateHaVipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssociateHaVip")

	return
}

func NewAssociateHaVipResponse() (response *AssociateHaVipResponse) {
	response = &AssociateHaVipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssociateHaVip 将高可用虚拟IP绑定到一台ZEC实例。
func (c *Client) AssociateHaVip(request *AssociateHaVipRequest) (response *AssociateHaVipResponse, err error) {
	response = NewAssociateHaVipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewUnassociateHaVipRequest() (request *UnassociateHaVipRequest) {
	request = &UnassociateHaVipRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassociateHaVip")

	return
}

func NewUnassociateHaVipResponse() (response *UnassociateHaVipResponse) {
	response = &UnassociateHaVipResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassociateHaVip 将高可用虚拟IP从实例解绑。
func (c *Client) UnassociateHaVip(request *UnassociateHaVipRequest) (response *UnassociateHaVipResponse, err error) {
	response = NewUnassociateHaVipResponse()
	err = c.ApiCall(request, response)
	return
}

func NewAssignNetworkInterfaceIpv6Request() (request *AssignNetworkInterfaceIpv6Request) {
	request = &AssignNetworkInterfaceIpv6Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "AssignNetworkInterfaceIpv6")

	return
}

func NewAssignNetworkInterfaceIpv6Response() (response *AssignNetworkInterfaceIpv6Response) {
	response = &AssignNetworkInterfaceIpv6Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// AssignNetworkInterfaceIpv6 为指定网卡分配IPv6地址。
func (c *Client) AssignNetworkInterfaceIpv6(request *AssignNetworkInterfaceIpv6Request) (response *AssignNetworkInterfaceIpv6Response, err error) {
	response = NewAssignNetworkInterfaceIpv6Response()
	err = c.ApiCall(request, response)
	return
}

func NewUnassignNetworkInterfaceIpv6Request() (request *UnassignNetworkInterfaceIpv6Request) {
	request = &UnassignNetworkInterfaceIpv6Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "UnassignNetworkInterfaceIpv6")

	return
}

func NewUnassignNetworkInterfaceIpv6Response() (response *UnassignNetworkInterfaceIpv6Response) {
	response = &UnassignNetworkInterfaceIpv6Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// UnassignNetworkInterfaceIpv6 释放指定网卡上的IPv6地址。
func (c *Client) UnassignNetworkInterfaceIpv6(request *UnassignNetworkInterfaceIpv6Request) (response *UnassignNetworkInterfaceIpv6Response, err error) {
	response = NewUnassignNetworkInterfaceIpv6Response()
	err = c.ApiCall(request, response)
	return
}

func NewModifyIpv6BandwidthRequest() (request *ModifyIpv6BandwidthRequest) {
	request = &ModifyIpv6BandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyIpv6Bandwidth")

	return
}

func NewModifyIpv6BandwidthResponse() (response *ModifyIpv6BandwidthResponse) {
	response = &ModifyIpv6BandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyIpv6Bandwidth 调整公网IPv6的带宽限速。
func (c *Client) ModifyIpv6Bandwidth(request *ModifyIpv6BandwidthRequest) (response *ModifyIpv6BandwidthResponse, err error) {
	response = NewModifyIpv6BandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyIpv6TrafficPackageRequest() (request *ModifyIpv6TrafficPackageRequest) {
	request = &ModifyIpv6TrafficPackageRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyIpv6TrafficPackage")

	return
}

func NewModifyIpv6TrafficPackageResponse() (response *ModifyIpv6TrafficPackageResponse) {
	response = &ModifyIpv6TrafficPackageResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyIpv6TrafficPackage 调整公网IPv6流量包。
func (c *Client) ModifyIpv6TrafficPackage(request *ModifyIpv6TrafficPackageRequest) (response *ModifyIpv6TrafficPackageResponse, err error) {
	response = NewModifyIpv6TrafficPackageResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteIpv6AddressesRequest() (request *DeleteIpv6AddressesRequest) {
	request = &DeleteIpv6AddressesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteIpv6Addresses")

	return
}

func NewDeleteIpv6AddressesResponse() (response *DeleteIpv6AddressesResponse) {
	response = &DeleteIpv6AddressesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteIpv6Addresses 批量删除公网IPv6。逐个独立处理，部分失败不影响其余项，失败项通过failedIpv6Addresses返回其错误码与错误信息。
func (c *Client) DeleteIpv6Addresses(request *DeleteIpv6AddressesRequest) (response *DeleteIpv6AddressesResponse, err error) {
	response = NewDeleteIpv6AddressesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPricePublicIpv6Request() (request *InquiryPricePublicIpv6Request) {
	request = &InquiryPricePublicIpv6Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPricePublicIpv6")

	return
}

func NewInquiryPricePublicIpv6Response() (response *InquiryPricePublicIpv6Response) {
	response = &InquiryPricePublicIpv6Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPricePublicIpv6 查询分配公网IPv6的价格，支持流量包与固定带宽两种计费方式。
func (c *Client) InquiryPricePublicIpv6(request *InquiryPricePublicIpv6Request) (response *InquiryPricePublicIpv6Response, err error) {
	response = NewInquiryPricePublicIpv6Response()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceModifyIpv6BandwidthRequest() (request *InquiryPriceModifyIpv6BandwidthRequest) {
	request = &InquiryPriceModifyIpv6BandwidthRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceModifyIpv6Bandwidth")

	return
}

func NewInquiryPriceModifyIpv6BandwidthResponse() (response *InquiryPriceModifyIpv6BandwidthResponse) {
	response = &InquiryPriceModifyIpv6BandwidthResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceModifyIpv6Bandwidth 查询调整IPv6带宽后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceModifyIpv6Bandwidth(request *InquiryPriceModifyIpv6BandwidthRequest) (response *InquiryPriceModifyIpv6BandwidthResponse, err error) {
	response = NewInquiryPriceModifyIpv6BandwidthResponse()
	err = c.ApiCall(request, response)
	return
}

func NewInquiryPriceChangeIpv6InternetChargeTypeRequest() (request *InquiryPriceChangeIpv6InternetChargeTypeRequest) {
	request = &InquiryPriceChangeIpv6InternetChargeTypeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "InquiryPriceChangeIpv6InternetChargeType")

	return
}

func NewInquiryPriceChangeIpv6InternetChargeTypeResponse() (response *InquiryPriceChangeIpv6InternetChargeTypeResponse) {
	response = &InquiryPriceChangeIpv6InternetChargeTypeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// InquiryPriceChangeIpv6InternetChargeType 查询变更IPv6网络计费模式后的价格。同时通过previousPrices返回变更前各计费项当前生效的价格，用于对比出哪些计费项发生了调价。
func (c *Client) InquiryPriceChangeIpv6InternetChargeType(request *InquiryPriceChangeIpv6InternetChargeTypeRequest) (response *InquiryPriceChangeIpv6InternetChargeTypeResponse, err error) {
	response = NewInquiryPriceChangeIpv6InternetChargeTypeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest() (request *ModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest) {
	request = &ModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "ModifyNetworkInterfacePublicIPv6BandwidthLimitMode")

	return
}

func NewModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse() (response *ModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse) {
	response = &ModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// ModifyNetworkInterfacePublicIPv6BandwidthLimitMode 修改指定公网IPv6的带宽限速模式。
func (c *Client) ModifyNetworkInterfacePublicIPv6BandwidthLimitMode(request *ModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest) (response *ModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse, err error) {
	response = NewModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeIpv6AddressesRequest() (request *DescribeIpv6AddressesRequest) {
	request = &DescribeIpv6AddressesRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeIpv6Addresses")

	return
}

func NewDescribeIpv6AddressesResponse() (response *DescribeIpv6AddressesResponse) {
	response = &DescribeIpv6AddressesResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeIpv6Addresses 指定条件查询已分配的公网IPv6信息。用户可以根据ID、名称、绑定的资源等信息来搜索。
func (c *Client) DescribeIpv6Addresses(request *DescribeIpv6AddressesRequest) (response *DescribeIpv6AddressesResponse, err error) {
	response = NewDescribeIpv6AddressesResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeNetworkInterfacePublicIPv6Request() (request *DescribeNetworkInterfacePublicIPv6Request) {
	request = &DescribeNetworkInterfacePublicIPv6Request{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeNetworkInterfacePublicIPv6")

	return
}

func NewDescribeNetworkInterfacePublicIPv6Response() (response *DescribeNetworkInterfacePublicIPv6Response) {
	response = &DescribeNetworkInterfacePublicIPv6Response{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeNetworkInterfacePublicIPv6 查询指定弹性网卡（vNIC）上已分配的公网IPv6地址及其计费、带宽配置信息。
func (c *Client) DescribeNetworkInterfacePublicIPv6(request *DescribeNetworkInterfacePublicIPv6Request) (response *DescribeNetworkInterfacePublicIPv6Response, err error) {
	response = NewDescribeNetworkInterfacePublicIPv6Response()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeUsableByoAsnsRequest() (request *DescribeUsableByoAsnsRequest) {
	request = &DescribeUsableByoAsnsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeUsableByoAsns")

	return
}

func NewDescribeUsableByoAsnsResponse() (response *DescribeUsableByoAsnsResponse) {
	response = &DescribeUsableByoAsnsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeUsableByoAsns 返回可作为BYOIP起源ASN使用的ASN号列表。
func (c *Client) DescribeUsableByoAsns(request *DescribeUsableByoAsnsRequest) (response *DescribeUsableByoAsnsResponse, err error) {
	response = NewDescribeUsableByoAsnsResponse()
	err = c.ApiCall(request, response)
	return
}

func NewVerifyByoAsnRequest() (request *VerifyByoAsnRequest) {
	request = &VerifyByoAsnRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "VerifyByoAsn")

	return
}

func NewVerifyByoAsnResponse() (response *VerifyByoAsnResponse) {
	response = &VerifyByoAsnResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// VerifyByoAsn 确认指定自带ASN在RIR上的export声明是否已生效。
func (c *Client) VerifyByoAsn(request *VerifyByoAsnRequest) (response *VerifyByoAsnResponse, err error) {
	response = NewVerifyByoAsnResponse()
	err = c.ApiCall(request, response)
	return
}

func NewRegenerateByoAsnVerifyCodeRequest() (request *RegenerateByoAsnVerifyCodeRequest) {
	request = &RegenerateByoAsnVerifyCodeRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "RegenerateByoAsnVerifyCode")

	return
}

func NewRegenerateByoAsnVerifyCodeResponse() (response *RegenerateByoAsnVerifyCodeResponse) {
	response = &RegenerateByoAsnVerifyCodeResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// RegenerateByoAsnVerifyCode 为指定自带ASN重新签发校验码，旧校验码同时失效。
func (c *Client) RegenerateByoAsnVerifyCode(request *RegenerateByoAsnVerifyCodeRequest) (response *RegenerateByoAsnVerifyCodeResponse, err error) {
	response = NewRegenerateByoAsnVerifyCodeResponse()
	err = c.ApiCall(request, response)
	return
}

func NewCreateByoAsnRequest() (request *CreateByoAsnRequest) {
	request = &CreateByoAsnRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "CreateByoAsn")

	return
}

func NewCreateByoAsnResponse() (response *CreateByoAsnResponse) {
	response = &CreateByoAsnResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// CreateByoAsn 提交自带ASN并获取用于归属校验的校验码。
func (c *Client) CreateByoAsn(request *CreateByoAsnRequest) (response *CreateByoAsnResponse, err error) {
	response = NewCreateByoAsnResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDeleteByoAsnRequest() (request *DeleteByoAsnRequest) {
	request = &DeleteByoAsnRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DeleteByoAsn")

	return
}

func NewDeleteByoAsnResponse() (response *DeleteByoAsnResponse) {
	response = &DeleteByoAsnResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DeleteByoAsn 删除指定自带ASN。删除前需确保该ASN下没有已宣告的BYOIP段。
func (c *Client) DeleteByoAsn(request *DeleteByoAsnRequest) (response *DeleteByoAsnResponse, err error) {
	response = NewDeleteByoAsnResponse()
	err = c.ApiCall(request, response)
	return
}

func NewDescribeByoAsnsRequest() (request *DescribeByoAsnsRequest) {
	request = &DescribeByoAsnsRequest{
		BaseRequest: &common.BaseRequest{},
	}
	request.Init().InitWithApiInfo(SERVICE, APIVersion, "DescribeByoAsns")

	return
}

func NewDescribeByoAsnsResponse() (response *DescribeByoAsnsResponse) {
	response = &DescribeByoAsnsResponse{
		BaseResponse: &common.BaseResponse{},
	}
	return
}

// DescribeByoAsns 查询一个或多个自带ASN的详细信息。
func (c *Client) DescribeByoAsns(request *DescribeByoAsnsRequest) (response *DescribeByoAsnsResponse, err error) {
	response = NewDescribeByoAsnsResponse()
	err = c.ApiCall(request, response)
	return
}

