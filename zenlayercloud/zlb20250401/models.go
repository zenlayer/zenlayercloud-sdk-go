package zlb

import "github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"


type DescribeLoadBalancerRegionsRequest struct {
    *common.BaseRequest

}

type DescribeLoadBalancerRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLoadBalancerRegionsResponseParams `json:"response,omitempty"`

}

// DescribeLoadBalancerRegionsResponseParams 
type DescribeLoadBalancerRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Regions 节点列表。
    Regions []*Region `json:"regions,omitempty"`

}

// Region 描述节点的基本信息。包括节点ID、名称等。
type Region struct {

    // RegionId 支持售卖的区域。
    RegionId *string `json:"regionId,omitempty"`

    // CityName 节点所属的城市名称。
    CityName *string `json:"cityName,omitempty"`

    // CityCode 城市对应的三字码。
    CityCode *string `json:"cityCode,omitempty"`

    // SupportPrivateIp 该区域是否支持负载均衡内网IP。
    SupportPrivateIp *bool `json:"supportPrivateIp,omitempty"`

}

// DescribeLoadBalancersRequest 
type DescribeLoadBalancersRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **zec:DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 根据负载均衡后端服务器所属的VPC网络ID过滤。
    // 可通过调用 **zec:DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // IpStackType 根据IP堆栈类型过滤。
    // 负载均衡实例只支持单栈，即`IPv4`或`IPv6`。
    IpStackType *string `json:"ipStackType,omitempty"`

    // LoadBalancerIds 负载均衡实例ID集合。
    // 实例ID数量上限为100个。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

    // LoadBalancerName 负载均衡实例名称。
    // 可以在末尾加入*以支持模糊匹配。
    LoadBalancerName *string `json:"loadBalancerName,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

    // SecurityGroupId 负载均衡实例绑定的安全组ID。
    // 可通过调用 **zec:DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

// Tag 描述一个标签键值对的信息。
type Tag struct {

    // Key 标签键。
    // 长度限制：1～64个字符。
    Key *string `json:"key,omitempty"`

    // Value 标签值。
    // 长度限制：1～64个字符。
    Value *string `json:"value,omitempty"`

}

type DescribeLoadBalancersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLoadBalancersResponseParams `json:"response,omitempty"`

}

// DescribeLoadBalancersResponseParams 
type DescribeLoadBalancersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的负载均衡实例总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的负载均衡实例列表。
    DataSet []*LoadBalancer `json:"dataSet,omitempty"`

}

// LoadBalancer 描述负载均衡实例的信息。
type LoadBalancer struct {

    // RegionId 区域节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // LoadBalancerId 负载均衡器ID。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // LoadBalancerName 负载均衡期名称。
    LoadBalancerName *string `json:"loadBalancerName,omitempty"`

    // VpcId 负载均衡后端服务器所属的VPC网络ID。
    VpcId *string `json:"vpcId,omitempty"`

    // Deprecated: SubnetId 已废弃，请不要使用。
    // SubnetId 已废弃。
    // 仅对`IPv4`负载均衡有意义：创建时指定的子网，健康检查源IP分配在该子网，未指定时为空。
    // `IPv6`负载均衡不使用该字段，新建实例恒为空；其公网VIP可分配自同一VPC下的多个子网。
    SubnetId *string `json:"subnetId,omitempty"`

    // IpStackType IP堆栈类型。
    // 负载均衡实例只支持单栈，即`IPv4`或`IPv6`。
    IpStackType *string `json:"ipStackType,omitempty"`

    // Status 负载均衡实例的状态。
    Status *string `json:"status,omitempty"`

    // PublicIpAddress 负载均衡实例的公网VIP列表。
    // `IPv4`类型返回单个地址（如`128.0.0.1`）；`IPv6`类型返回带掩码的网段（如`2001:db8::/96`），而非网段内的单个地址。
    PublicIpAddress []string `json:"publicIpAddress,omitempty"`

    // PrivateIpAddress 负载均衡实例的内网VIP列表。
    PrivateIpAddress []string `json:"privateIpAddress,omitempty"`

    // HealthCheckPrivateIps 负载均衡实例的健康检查内网IP列表。
    HealthCheckPrivateIps []string `json:"healthCheckPrivateIps,omitempty"`

    // ListenerCount 负载均衡器下监听器的数量。
    ListenerCount *int64 `json:"listenerCount,omitempty"`

    // BackendServerCount 负载均衡器下所有监听器绑定的后端服务器数量之和。
    // 按后端服务器的内网IP统计，同一台服务器的多个内网IP分别计数。
    BackendServerCount *int `json:"backendServerCount,omitempty"`

    // CreateTime 创建时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroup 关联的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 该负载均衡器关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // SecurityGroupId 负载均衡实例绑定的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

// ResourceGroupInfo 描述资源所在资源组的相关信息，包括资源组名称和ID。
type ResourceGroupInfo struct {

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

}

// Tags 描述资源关联的标签信息。
type Tags struct {

    // Tags 标签对列表。
    Tags []*Tag `json:"tags,omitempty"`

}

// InquiryPriceCreateLoadBalancerRequest 
type InquiryPriceCreateLoadBalancerRequest struct {
    *common.BaseRequest

    // RegionId 区域节点ID。
    // 可通过调用 **zec:DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // IpStackType IP堆栈类型。
    // 负载均衡实例只支持单栈，即`IPv4`或`IPv6`，不支持双栈。
    // 指定为`IPv6`且指定`internetChargeType`时，按创建时一并分配1个公网IPv6网段计价（网段免费，返回`ipv6Price`与`ipv6NetworkPrice`），线路固定为BGP，不能指定`networkLineType`。
    IpStackType *string `json:"ipStackType,omitempty"`

    // InternetChargeType IP网络计费模式。
    // **使用已有EIP创建负载均衡时请勿传本参数**——不传表示本次不新建EIP，询价结果中不含EIP相关费用；传了则按新建EIP计价，会多算一份EIP费用。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Deprecated: IpNetworkType 已废弃，请不要使用。
    // IpNetworkType IP的网络类型。
    // 已废弃，请使用`networkLineType`。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

    // NetworkLineType IP的网络类型。
    // 仅`ipStackType`为`IPv4`时可指定；`IPv6`的线路固定为BGP，指定将返回`INVALID_PARAMETER_CONFLICT`。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps EIP的最大出带宽。单位为Mbps。最大限制通常为10000，如果有额外要求，请联系Support。当`internetChargeType`为`ByBandwidth`时，此参数必填。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // TrafficPackageSize 流量包大小。
    // 指定此参数时，IP网络计费模式(`internetChargeType`)需为`ByTrafficPackage`，否则该参数不生效。
    // 仅当计费周期为月时支持设置，小时计费不支持。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // 指定此参数时，IP网络计费模式(`internetChargeType`)需为`BandwidthCluster`，否则该参数不生效。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

}

type InquiryPriceCreateLoadBalancerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateLoadBalancerResponseParams `json:"response,omitempty"`

}

// InquiryPriceCreateLoadBalancerResponseParams 
type InquiryPriceCreateLoadBalancerResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // LoadBalancerInstancePrice 负载均衡实例的价格。
    LoadBalancerInstancePrice *PriceItem `json:"loadBalancerInstancePrice,omitempty"`

    // EipPrice 弹性IP的价格。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // EipNetworkPrice 弹性IP的网络计费的价格。
    EipNetworkPrice *PriceItem `json:"eipNetworkPrice,omitempty"`

    // EipNetworkPrices 各流量方向的带宽价格明细。
    // PathBasedBandwidthIP线路返回多项（eipNetworkPrice为null）；其他线路返回单项（trafficType=ALL）。
    EipNetworkPrices []*BandwidthPriceResponseItem `json:"eipNetworkPrices,omitempty"`

    // LcuPrice 负载均衡实例LCU的价格。
    LcuPrice *PriceItem `json:"lcuPrice,omitempty"`

    // Ipv6Price 公网IPv6网段的价格。
    // 仅`ipStackType`为`IPv6`且指定了`internetChargeType`时返回，公网IPv6网段免费，价格恒为0。
    Ipv6Price *PriceItem `json:"ipv6Price,omitempty"`

    // Ipv6NetworkPrice 公网IPv6的网络计费的价格。
    // 仅`ipStackType`为`IPv6`且指定了`internetChargeType`时返回；共享带宽包计费(`BandwidthCluster`)时为空。
    Ipv6NetworkPrice *PriceItem `json:"ipv6NetworkPrice,omitempty"`

}

// PriceItem 描述价格的信息。
type PriceItem struct {

    // Discount 折扣大小。
    // 如80.0代表8折。
    Discount *float64 `json:"discount,omitempty"`

    // DiscountPrice 后付费的单元折后价格。
    // 后付费模式使用，如果价格为阶梯价格，该项为null。
    DiscountPrice *float64 `json:"discountPrice,omitempty"`

    // OriginalPrice 预付费的原价。
    // 预付费模式使用，后付费该值为 null。
    OriginalPrice *float64 `json:"originalPrice,omitempty"`

    // UnitPrice 后付费的单元原始价格。
    // 后付费模式使用，如果价格为阶梯价格，该项为null。
    UnitPrice *float64 `json:"unitPrice,omitempty"`

    // DiscountUnitPrice 后付费的单元折后价格。
    // 后付费模式使用，如果价格为阶梯价格，该项为null。
    DiscountUnitPrice *float64 `json:"discountUnitPrice,omitempty"`

    // ChargeUnit 后付费计价单元。
    // 后付费模式使用，可取值范围：<br/>HOUR: 表示计价单元是按每小时来计算。
    // DAY: 表示计价单元是按天来计算。
    // MONTH: 表示计价单元是按月来计算，95计费则是这种。
    ChargeUnit *string `json:"chargeUnit,omitempty"`

    // StepPrices 后付费阶梯价格。
    // 后付费模式使用，如果非阶梯价格，该项为null。
    StepPrices []*StepPrice `json:"stepPrices,omitempty"`

    // AmountUnit 用量单位。
    // 比如Mbps, LCU等。
    // 如果为null, 代表取不到值。
    AmountUnit *string `json:"amountUnit,omitempty"`

    // ExcessUnitPrice 超量原始价格。
    ExcessUnitPrice *float64 `json:"excessUnitPrice,omitempty"`

    // ExcessDiscountUnitPrice 超量折扣后价格。
    ExcessDiscountUnitPrice *float64 `json:"excessDiscountUnitPrice,omitempty"`

    // ExcessAmountUnit 超量用量单位。
    // 如果为null, 代表取不到值。
    ExcessAmountUnit *string `json:"excessAmountUnit,omitempty"`

    // Category 价格所属类别。
    Category *string `json:"category,omitempty"`

}

// StepPrice 描述阶梯价格的信息。
type StepPrice struct {

    // StepStart 阶梯的起始值。
    StepStart *float64 `json:"stepStart,omitempty"`

    // StepEnd 阶梯的到达值。
    // 为null代表最后一级阶梯。
    StepEnd *float64 `json:"stepEnd,omitempty"`

    // UnitPrice 阶梯单价。
    UnitPrice *float64 `json:"unitPrice,omitempty"`

    // DiscountUnitPrice 阶梯折后价。
    DiscountUnitPrice *float64 `json:"discountUnitPrice,omitempty"`

}

// BandwidthPriceResponseItem 带宽价格明细。
type BandwidthPriceResponseItem struct {

    // TrafficType 流量方向类型。
    // LOCAL：境内；INTERNATIONAL：境外；ALL：全部方向。
    TrafficType *string `json:"trafficType,omitempty"`

    // Price 该方向的带宽价格。
    Price *PriceItem `json:"price,omitempty"`

}

// CreateLoadBalancerRequest 
type CreateLoadBalancerRequest struct {
    *common.BaseRequest

    // RegionId 区域节点ID。
    // 可通过调用 **zec:DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 负载均衡后端服务器所属的VPC网络ID。
    // `vpcId`和`subnetId`至少指定一个。
    // 仅指定`subnetId`时，取该子网所属的VPC。
    // 可通过调用 **zec:DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // SubnetId 子网ID。
    // 可以通过调用 **zec:DescribeSubnets** 获取。
    // `vpcId`和`subnetId`至少指定一个。
    // 该子网需与`regionId`同区域，同时指定`vpcId`时还须属于该VPC。
    // `ipStackType`为`IPv4`时该子网需支持IPv4，用于分配健康检查内网IP，此参数可不指定（由系统在该VPC内选择）；为`IPv6`时该参数仅表示公网IPv6的来源子网：指定了`internetChargeType`时**必填**，且该子网需含公网IPv6网段（内网IPv6不满足），不指定将返回`MISSING_PARAMETER`；未指定`internetChargeType`时不生效。
    SubnetId *string `json:"subnetId,omitempty"`

    // PrivateIpSubnetId 内网VIP的来源子网ID。
    // 可以通过调用 **zec:DescribeSubnets** 获取。
    // 指定后，每个负载均衡实例创建时从该子网自动分配1个内网VIP；不指定则创建时不分配内网VIP，可在创建后调用 **AddLoadBalancersPrivateIps** 添加。
    // 该子网需支持IPv4，与`regionId`同区域且属于负载均衡所在的VPC。
    // 仅`ipStackType`为`IPv4`时可指定。
    // `regionId`所在地域需支持负载均衡内网IP，可调用 **DescribeLoadBalancerRegions** 查看`supportPrivateIp`；不支持时返回`OPERATION_DENIED_LB_REGION_NOT_SUPPORT_PRIVATE_IP`。
    // 负载均衡内网IP需团队开通后使用，未开通时返回`OPERATION_DENIED_LB_PRIVATE_IP_NOT_ENABLED`。
    // 内网VIP与公网IP共同占用单个负载均衡的VIP配额。
    PrivateIpSubnetId *string `json:"privateIpSubnetId,omitempty"`

    // HealthCheckPrivateIps 健康检查内网源IP地址，数量必须为2。
    // 指定`subnetId`时，不填则从该子网中随机分配2个可用的内网IPv4地址作为健康检查源IP，每个负载均衡实例占用2个地址，该子网剩余可用内网IPv4地址不足时将返回`INVALID_SUBNET_IPV4_INSUFFICIENT`，分配结果可调用 **DescribeLoadBalancers** 查询。
    // 不指定`subnetId`时，此参数无效。
    // 仅`ipStackType`为`IPv4`时可指定：为`IPv6`时健康检查段由系统从该子网的公网IPv6网段自动分配，指定本参数将返回`INVALID_PARAMETER_CONFLICT`。
    HealthCheckPrivateIps []string `json:"healthCheckPrivateIps,omitempty"`

    // LoadBalancerName 负载均衡实例名称。
    // 长度为1～64个字符。
    LoadBalancerName *string `json:"loadBalancerName,omitempty"`

    // IpStackType IP堆栈类型。
    // 负载均衡实例只支持单栈，即`IPv4`或`IPv6`，不支持双栈。
    // 指定为`IPv6`时：指定`internetChargeType`表示创建时一并为每个实例分配1个公网IPv6网段，线路固定为BGP，此时`subnetId`必填、不能指定`networkLineType`；不指定则创建时不分配公网IPv6，之后可通过 **zlb:AssignLoadBalancerIpv6** 接口分配。
    // `IPv6`不能指定`eipIds`——EIP均为IPv4。
    IpStackType *string `json:"ipStackType,omitempty"`

    // EipIds 指定绑定到新建负载均衡实例的已有弹性公网IP的ID列表。
    // 支持单IP（掩码`/32`）与网段类型的EIP，可调用 **zec:DescribeEips** 查询。
    // 所有EIP需与`regionId`同区域且处于未绑定状态。
    // 指定此参数时，`internetChargeType`、`networkLineType`、`bandwidthMbps`、`trafficPackageSize`、`bandwidthClusterId`均不生效，系统不再为该实例新建EIP，且`number`只能为1。
    // 仅`ipStackType`为`IPv4`时可指定。
    EipIds []string `json:"eipIds,omitempty"`

    // InternetChargeType IP网络计费模式。
    // 指定`eipIds`时该参数不生效。
    // `ipStackType`为`IPv6`时作用于创建时分配的公网IPv6。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Deprecated: IpNetworkType 已废弃，请不要使用。
    // IpNetworkType IP的网络类型。
    // 已废弃，请使用`networkLineType`。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

    // NetworkLineType IP的网络类型。
    // 仅`ipStackType`为`IPv4`时可指定；`IPv6`的线路固定为BGP，指定将返回`INVALID_PARAMETER_CONFLICT`。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps EIP的最大出带宽。单位为Mbps。最大限制通常为10000，如果有额外要求，请联系Support。当`internetChargeType`为`ByBandwidth`时，此参数必填。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // TrafficPackageSize 流量包大小。
    // 指定此参数时，IP网络计费模式(`internetChargeType`)需为`ByTrafficPackage`，否则该参数不生效。
    // 仅当计费周期为月时支持设置，小时计费不支持。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // 指定此参数时，IP网络计费模式(`internetChargeType`)需为`BandwidthCluster`，否则该参数不生效。
    // 新建公网IP时，须为本账号下的共享带宽包，且其城市与线路须与负载均衡所在节点及公网IP的线路类型(`networkLineType`)一致。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // ResourceGroupId 资源组ID。
    // 如果不指定，则会创建在默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Number 创建负载均衡的个数。
    Number *int `json:"number,omitempty"`

    // MarketingOptions 市场活动的相关信息。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建负载均衡时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // SecurityGroupId 负载均衡实例绑定的安全组ID。
    // 可以通过调用 **zec:DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // DryRun 是否只预检本次请求。
    // 为`true`时只做受理校验（子网、安全组、配额、内网VIP余量、带宽、共享带宽包、新建公网IP的库存等），不创建负载均衡、不产生订单；校验不通过时返回对应错误码，通过时`orderNumber`为空、`loadBalancerIds`为空列表。
    // 库存在预检之后仍可能被占用，实际创建时仍可能因库存不足失败。
    DryRun *bool `json:"dryRun,omitempty"`

}

// MarketingInfo 描述市场活动的相关信息。
type MarketingInfo struct {

    // DiscountCode 使用市场发放的折扣码。
    // 如果折扣码不存在，最终折扣将不会生效。
    DiscountCode *string `json:"discountCode,omitempty"`

    // UsePocVoucher 是否使用POC代金券。
    // 如果系统不存在POC代金券，相关创建流程会失败。
    UsePocVoucher *bool `json:"usePocVoucher,omitempty"`

}

// TagAssociation 描述创建资源时同时绑定的标签对的信息。
type TagAssociation struct {

    // Tags 标签对列表。
    Tags []*Tag `json:"tags,omitempty"`

}

type CreateLoadBalancerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateLoadBalancerResponseParams `json:"response,omitempty"`

}

// CreateLoadBalancerResponseParams 
type CreateLoadBalancerResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 下单编号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // LoadBalancerIds 由负载均衡实例唯一ID组成的集合。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

}

// ModifyLoadBalancersAttributeRequest 
type ModifyLoadBalancersAttributeRequest struct {
    *common.BaseRequest

    // LoadBalancerIds 负载均衡实例ID列表。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

    // LoadBalancerName 负载均衡实例的名称。
    LoadBalancerName *string `json:"loadBalancerName,omitempty"`

}

type ModifyLoadBalancersAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AddLoadBalancersPrivateIpsRequest 
type AddLoadBalancersPrivateIpsRequest struct {
    *common.BaseRequest

    // PrivateIps 要加入的内网IP。
    // 单次最多20个。
    // 需在`subnetId`对应子网的CIDR范围内，且未被其它资源占用。
    PrivateIps []string `json:"privateIps,omitempty"`

    // LoadBalancerId 负载均衡ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // SubnetId 作为内网IP所在的子网ID。
    // 可以通过调用 **zec:DescribeSubnets** 获取。
    // 该子网所属的区域和VPC需与负载均衡实例一致。
    SubnetId *string `json:"subnetId,omitempty"`

}

type AddLoadBalancersPrivateIpsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteLoadBalancersPrivateIpsRequest 
type DeleteLoadBalancersPrivateIpsRequest struct {
    *common.BaseRequest

    // PrivateIps 要删除的内网IP集合。
    PrivateIps []string `json:"privateIps,omitempty"`

    // LoadBalancerId 负载均衡ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

}

type DeleteLoadBalancersPrivateIpsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// TerminateLoadBalancerRequest 
type TerminateLoadBalancerRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // EipIds 需要随实例一同释放的EIP ID列表。
    // 可通过调用 **DescribeEips** 并指定`associatedId`为该负载均衡实例ID获取。
    // 仅释放已绑定在该实例上的非默认EIP，其余ID将被忽略。
    // 不指定时不释放任何EIP。
    EipIds []string `json:"eipIds,omitempty"`

}

type TerminateLoadBalancerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RestoreLoadBalancerRequest 
type RestoreLoadBalancerRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

}

type RestoreLoadBalancerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeLoadBalancerMonitorDataRequest 
type DescribeLoadBalancerMonitorDataRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡器的监听器ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

    // MetricType 监控指标类型。
    MetricType *string `json:"metricType,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Step 查询数据点间隔。
    // 单位为分钟。
    // 支持参数：1,5。
    Step *int `json:"step,omitempty"`

}

type DescribeLoadBalancerMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLoadBalancerMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeLoadBalancerMonitorDataResponseParams 
type DescribeLoadBalancerMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // MaxValue 数据点的最大值。
    MaxValue *float64 `json:"maxValue,omitempty"`

    // MinValue 数据点的最小值。
    MinValue *float64 `json:"minValue,omitempty"`

    // AvgValue 数据点的平均值。
    AvgValue *float64 `json:"avgValue,omitempty"`

    // Metrics 监控数据集合。
    Metrics []*MetricValue `json:"metrics,omitempty"`

}

// MetricValue 描述监控指标的数据值。
type MetricValue struct {

    // Time 数据点时间。
    Time *string `json:"time,omitempty"`

    // Value 数据点的值。
    // 如果该值为null,表示取不到相应的值。
    Value *float64 `json:"value,omitempty"`

}

// SetSecurityGroupForLoadBalancersRequest 
type SetSecurityGroupForLoadBalancersRequest struct {
    *common.BaseRequest

    // SecurityGroupId 要更换的安全组ID。
    // 可以通过调用 **zec:DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // LoadBalancerIds 要更换安全组的负载均衡ID集合。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

}

type SetSecurityGroupForLoadBalancersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *SetSecurityGroupForLoadBalancersResponseParams `json:"response,omitempty"`

}

// SetSecurityGroupForLoadBalancersResponseParams 
type SetSecurityGroupForLoadBalancersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedLoadBalancerIds 更换失败的负载均衡实例集合。
    FailedLoadBalancerIds []string `json:"failedLoadBalancerIds,omitempty"`

}

// UnbindSecurityGroupFromLoadBalancersRequest 
type UnbindSecurityGroupFromLoadBalancersRequest struct {
    *common.BaseRequest

    // LoadBalancerIds 要解绑安全组的负载均衡ID集合。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

}

type UnbindSecurityGroupFromLoadBalancersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *UnbindSecurityGroupFromLoadBalancersResponseParams `json:"response,omitempty"`

}

// UnbindSecurityGroupFromLoadBalancersResponseParams 
type UnbindSecurityGroupFromLoadBalancersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedLoadBalancerIds 解绑失败的负载均衡实例集合。
    FailedLoadBalancerIds []string `json:"failedLoadBalancerIds,omitempty"`

}

// AssignLoadBalancerIpv6Request 
type AssignLoadBalancerIpv6Request struct {
    *common.BaseRequest

    // LoadBalancerId 要分配公网IPv6的负载均衡实例ID。
    // 仅`ipStackType`为`IPv6`的负载均衡实例可用。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // SubnetId 公网IPv6的来源子网ID。
    // 该子网须属于负载均衡实例所在的VPC、与负载均衡实例同区域，且含公网IPv6网段（内网IPv6不满足）。
    // 同一负载均衡实例的公网IPv6可分配自同一VPC下的多个子网。
    // 可通过调用 **zec:DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // VipCount 本次分配的公网IPv6数量。
    // 子网剩余可用公网IPv6不足时将返回`INVALID_SUBNET_IPV6_INSUFFICIENT`。
    VipCount *int `json:"vipCount,omitempty"`

    // InternetChargeType 公网IPv6的网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 公网IPv6的带宽限速。
    // 单位Mbps。
    // 网络计费方式为固定带宽(`ByBandwidth`)时必填。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // PackageSize 公网IPv6的流量包大小。
    // 单位为TB。
    // 值要求为0或0.1的倍数。
    // 网络计费方式为流量计费(`ByTrafficPackage`)时必填，且仅计费周期为月时支持设置。
    PackageSize *float64 `json:"packageSize,omitempty"`

    // ClusterId 公网IPv6所指定的共享带宽包ID。
    // 网络计费方式为共享带宽包计费(`BandwidthCluster`)时必填。
    ClusterId *string `json:"clusterId,omitempty"`

    // RateLimitMode 限速模式。
    // 严格模式(`STRICT`)必须同时指定`bandwidth`，否则返回`INVALID_RATE_LIMIT_MODE_REQUIRES_BANDWIDTH`。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type AssignLoadBalancerIpv6Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeListenersRequest 
type DescribeListenersRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例的ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerIds 要查询的负载均衡监听器ID列表。
    ListenerIds []string `json:"listenerIds,omitempty"`

    // Protocol 要查询的监听器协议类型。
    Protocol *string `json:"protocol,omitempty"`

}

type DescribeListenersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeListenersResponseParams `json:"response,omitempty"`

}

// DescribeListenersResponseParams 
type DescribeListenersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Listeners 监听器列表。
    Listeners []*Listener `json:"listeners,omitempty"`

}

// Listener 描述监听器的基本信息。
type Listener struct {

    // ListenerId 负载均衡监听器ID。
    ListenerId *string `json:"listenerId,omitempty"`

    // ListenerName 监听器的名称。
    ListenerName *string `json:"listenerName,omitempty"`

    // IpStackType 所属负载均衡实例的IP堆栈类型。
    // 监听器本身没有堆栈类型，该值取自其所属的负载均衡实例。
    IpStackType *string `json:"ipStackType,omitempty"`

    // Protocol 监听器协议。
    Protocol *string `json:"protocol,omitempty"`

    // Port 监听器端口。
    // 多个端口使用半角逗号（,）分隔。
    // 当端口是范围时用`-`连接，例如：10000-10005。
    // 端口的取值范围为0～65535，0代表全范围端口。
    // 如果传多个单独的端口连续，将会被自动聚合为范围端口。
    Port *string `json:"port,omitempty"`

    // HealthCheck 监听器的健康检查信息。
    HealthCheck *HealthCheck `json:"healthCheck,omitempty"`

    // Scheduler 监听器的调度算法。
    Scheduler *string `json:"scheduler,omitempty"`

    // Kind 工作模式。
    Kind *string `json:"kind,omitempty"`

    // CreateTime 创建时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    CreateTime *string `json:"createTime,omitempty"`

    // Persistent 会话保持时间，单位秒。
    // 与`algoOpts`（调度算法高级选项）互斥，该监听器开启`algoOpts`时该字段恒为空/0。
    Persistent *int `json:"persistent,omitempty"`

    // AlgoOpts 调度算法高级选项。
    // 仅当工作模式（`kind`）为`DR`且调度算法（`scheduler`）为`mh`时才可能有值；未开启时该字段为空，查询接口不会返回`None`。
    // 开启后与会话保持（`persistent`）互斥。
    AlgoOpts *string `json:"algoOpts,omitempty"`

    // ProxyProtocol 是否开启ProxyProtocol。
    // `2`表示开启，`0`表示关闭。
    // 仅IPv4负载均衡实例的`TCP`协议、`FNAT`/`DNAT`工作模式监听器才可能开启，历史监听器均为关闭。
    ProxyProtocol *int `json:"proxyProtocol,omitempty"`

    // IdleTimeout 空闲超时时间，单位秒。
    IdleTimeout *int `json:"idleTimeout,omitempty"`

}

// HealthCheck 描述健康检查的相关信息。
type HealthCheck struct {

    // Enabled 是否开启健康检查。
    Enabled *bool `json:"enabled,omitempty"`

    // CheckType 健康检查使用的协议。
    // 当开启健康检查时，该字段必填。
    CheckType *string `json:"checkType,omitempty"`

    // CheckPort 健康检查端口。
    // 不指定时使用后端服务的端口，一般无需指定。
    // 当监听器端口为全端口（0）或范围端口，且健康检查类型为`TCP`或`HTTP_GET`时，该字段必填。
    CheckPort *int `json:"checkPort,omitempty"`

    // CheckDelayLoop 健康检查的检查间隔时间。
    // 单位：秒。
    CheckDelayLoop *int `json:"checkDelayLoop,omitempty"`

    // CheckConnTimeout 健康检查的连接超时时间。
    // 单位：秒。
    CheckConnTimeout *int `json:"checkConnTimeout,omitempty"`

    // CheckRetry 检查重试次数。
    CheckRetry *int `json:"checkRetry,omitempty"`

    // CheckDelayTry 健康检查重试的间隔时间。
    // 单位：秒。
    CheckDelayTry *int `json:"checkDelayTry,omitempty"`

    // CheckHttpGetUrl 健康检查路径。
    // 仅适用于HTTP_GET的协议。
    // 如果指定，必须以/开头。
    CheckHttpGetUrl *string `json:"checkHttpGetUrl,omitempty"`

    // CheckHttpGetHost 健康检查请求的 Host。
    // 仅适用于HTTP_GET的协议。
    // 长度不超过255个字符，由英文句点（.）分隔的若干段组成，每段1～63个字符，仅支持字母、数字、连字符（-）和下划线（_），每段不能以连字符开头或结尾，整体不能以句点开头或结尾；不包含端口。
    // 不指定时不设置 Host。
    CheckHttpGetHost *string `json:"checkHttpGetHost,omitempty"`

    // CheckHttpStatusCode 健康检查状态码。
    // 仅适用于HTTP_GET的协议。
    CheckHttpStatusCode *int `json:"checkHttpStatusCode,omitempty"`

    // FailOpen 开启后，当所有后端健康检查均失败时，负载均衡器将暂视所有节点为健康，继续转发流量，以保障业务连续性。
    FailOpen *bool `json:"failOpen,omitempty"`

}

// CreateListenerRequest 
type CreateListenerRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerName 要创建的监听器名称。
    // 仅支持字母、数字、连字符(-)和句点(.)，且开头和结尾必须是字母或数字。
    ListenerName *string `json:"listenerName,omitempty"`

    // HealthCheck 健康检查相关参数。
    // 不传该参数、或将`healthCheck.enabled`设为`false`时，关闭健康检查。
    HealthCheck *HealthCheck `json:"healthCheck,omitempty"`

    // Protocol 监听器协议。
    Protocol *string `json:"protocol,omitempty"`

    // Scheduler 监听器的调度算法。
    Scheduler *string `json:"scheduler,omitempty"`

    // Port 监听器端口。
    // 多个端口使用半角逗号（,）分隔。
    // 当端口是范围时用`-`连接，例如：10000-10005。
    // 端口的取值范围为0～65535，0代表全范围端口。
    // 请注意端口不能和该监听器的其他端口有重叠。
    // 范围端口与全端口在配额计算中均按1个端口计。
    // 连续的单端口会被自动合并为区间端口后再保存和返回，例如`1,2,3,4,5`会被保存为`1-5`。
    Port *string `json:"port,omitempty"`

    // Kind 工作模式。
    // 若该负载均衡器已有监听器，默认沿用其工作模式；否则根据负载均衡实例所在的区域设定默认值（默认值可能为DNAT、FNAT）。
    // 同一负载均衡器下所有监听器工作模式必须一致，DR模式下监听器不支持设置为全端口（0）。
    // 负载均衡实例的`ipStackType`为`IPv6`时只支持`DR`，不指定时默认为`DR`。
    Kind *string `json:"kind,omitempty"`

    // Persistent 会话保持时间，单位秒。
    // 与`algoOpts`（调度算法高级选项）互斥：该监听器设置了`algoOpts`时不可传非0值。
    Persistent *int `json:"persistent,omitempty"`

    // IdleTimeout 空闲超时时间，单位秒。
    IdleTimeout *int `json:"idleTimeout,omitempty"`

    // AlgoOpts 调度算法高级选项。
    // 仅当工作模式（`kind`）为`DR`且调度算法（`scheduler`）为`mh`时可设置，其它组合传入将报错。
    // 创建时传`None`等价于不设置该字段。
    // 开启后与会话保持（`persistent`）互斥，不可同时设置非0值。
    // 负载均衡已绑定内网IP时不支持开启。
    AlgoOpts *string `json:"algoOpts,omitempty"`

    // ProxyProtocol 是否开启ProxyProtocol，开启后将通过ProxyProtocol协议携带客户端地址到后端服务器。
    // `2`表示开启，`0`表示关闭，不传等价于关闭。
    // 仅当负载均衡实例的`ipStackType`为`IPv4`、监听协议为`TCP`且工作模式（`kind`）为`FNAT`或`DNAT`时可开启，其它组合传`2`将报错。
    ProxyProtocol *int `json:"proxyProtocol,omitempty"`

}

type CreateListenerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateListenerResponseParams `json:"response,omitempty"`

}

// CreateListenerResponseParams 
type CreateListenerResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ListenerId 创建的监听器ID。
    ListenerId *string `json:"listenerId,omitempty"`

}

// ModifyListenerRequest 
type ModifyListenerRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡器ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡器的监听器ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

    // ListenerName 负载均衡器的监听器名称。
    // 不传则不会进行修改。
    ListenerName *string `json:"listenerName,omitempty"`

    // HealthCheck 负载均衡器的监听器健康检查。
    // 不传则不会修改，如果开启或关闭，请设置`HealthCheck.enabled`字段。
    HealthCheck *HealthCheck `json:"healthCheck,omitempty"`

    // Scheduler 监听器的调度算法。
    // 不传则不会进行修改。
    Scheduler *string `json:"scheduler,omitempty"`

    // Port 监听器端口。
    // 多个端口使用半角逗号（,）分隔。
    // 当端口是范围时用`-`连接，例如：10000-10005。
    // 端口的取值范围为0～65535，0代表全范围端口。
    // 不指定将不会进行修改。
    // 范围端口与全端口在配额计算中均按1个端口计。
    // 连续的单端口会被自动合并为区间端口后再保存和返回，例如`1,2,3,4,5`会被保存为`1-5`。
    Port *string `json:"port,omitempty"`

    // Kind 工作模式。
    // 修改为`DR`模式后，后端服务器上已指定的端口将失效，一律跟随监听器端口。
    // 修改后必须与该负载均衡器下其他监听器的工作模式保持一致。
    // DR模式下监听器不支持设置为全端口（0）；监听器当前端口已是全端口（0）时，也不允许修改为`DR`。
    // 负载均衡实例的`ipStackType`为`IPv6`时只支持`DR`。
    Kind *string `json:"kind,omitempty"`

    // Persistent 会话保持时间，单位秒。
    // 与`algoOpts`（调度算法高级选项）互斥：若该监听器已开启`algoOpts`，不可修改为非0值，需一并传`algoOpts=None`将其清空。
    Persistent *int `json:"persistent,omitempty"`

    // IdleTimeout 空闲超时时间，单位秒。
    IdleTimeout *int `json:"idleTimeout,omitempty"`

    // AlgoOpts 调度算法高级选项。
    // 仅当工作模式（`kind`）为`DR`且调度算法（`scheduler`）为`mh`时可设置。
    // 不传表示不修改该字段；传`None`表示显式清空已开启的选项。
    // 校验按修改后生效的最终状态判定：若该监听器已开启此选项，把`kind`或`scheduler`改为其它组合时也需一并传`None`。
    // 开启后与会话保持（`persistent`）互斥：若该监听器已开启此选项，把`persistent`改为非0值同样会报错，需一并传`None`将其清空。
    // 负载均衡已绑定内网IP时不支持开启。
    AlgoOpts *string `json:"algoOpts,omitempty"`

    // ProxyProtocol 是否开启ProxyProtocol。
    // `2`表示开启，`0`表示关闭，不传表示不修改。
    // 仅当负载均衡实例的`ipStackType`为`IPv4`、监听协议为`TCP`且工作模式（`kind`）为`FNAT`或`DNAT`时可开启；校验按修改后生效的最终状态判定：若该监听器已开启，把`kind`改为`DR`时需一并传`0`关闭。
    ProxyProtocol *int `json:"proxyProtocol,omitempty"`

}

type ModifyListenerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteListenerRequest 
type DeleteListenerRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 监听器ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

}

type DeleteListenerResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeBackendsRequest 
type DescribeBackendsRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡监听器的ID。
    // 如果未指定，则查询所有后端。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

}

type DescribeBackendsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBackendsResponseParams `json:"response,omitempty"`

}

// DescribeBackendsResponseParams 
type DescribeBackendsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Backends 负载均衡的后端服务器列表。
    Backends []*ListenerBackend `json:"backends,omitempty"`

}

// ListenerBackend 描述监听器后端服务器信息。
type ListenerBackend struct {

    // InstanceId 实例ID。
    // 可通过调用 **zec:DescribeInstances** 从返回的instanceId字段获取。
    // 后端为其他账号的实例时为空，此时通过`nicId`识别。
    InstanceId *string `json:"instanceId,omitempty"`

    // PrivateIpAddress 实例上绑定网卡的私网IP地址。
    // 负载均衡实例的`ipStackType`为`IPv6`时，返回的是该实例网卡上的IPv6地址。
    PrivateIpAddress *string `json:"privateIpAddress,omitempty"`

    // NicId 后端IP所在网卡的ID。
    // 仅当后端为其他账号的实例时返回，可通过调用 **zec:DescribeNetworkInterfaces** 查询该网卡。
    NicId *string `json:"nicId,omitempty"`

    // Weight 后端服务修改后的转发权重。
    // 创建绑定服务器时默认值为100；修改时如果不指定，则不会修改。
    // 删除时不需要指定该参数。
    Weight *int `json:"weight,omitempty"`

    // BackendPort 请求转发和健康检查的目标端口。
    // 如果为空，将跟随监听器端口配置。
    // 删除时不需要指定该参数。
    BackendPort *int `json:"backendPort,omitempty"`

    // ListenerId 负载均衡监听器ID。
    ListenerId *string `json:"listenerId,omitempty"`

    // ListenerName 监听器的名称。
    ListenerName *string `json:"listenerName,omitempty"`

    // Protocol 监听器协议。
    Protocol *string `json:"protocol,omitempty"`

    // ListenerPort 监听器端口。
    // 多个端口使用半角逗号（,）分隔。
    // 当端口是范围时用`-`连接，例如：10000-10005。
    ListenerPort *string `json:"listenerPort,omitempty"`

}

// RegisterBackendRequest 
type RegisterBackendRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例的ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡监听器的ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

    // BackendServers 要绑定的后端服务器列表。
    // 注意：同一个实例在同一个监听器里只能存在一个。
    BackendServers []*BackendServer `json:"backendServers,omitempty"`

}

// BackendServer 后端服务器信息。
type BackendServer struct {

    // InstanceId 实例ID。
    // 如果是zec实例作为后端服务器，可通过调用 **zec:DescribeInstances** 从返回的instanceId字段获取。
    // 解绑时，对于存在实例ID的，该字段必传。
    InstanceId *string `json:"instanceId,omitempty"`

    // PrivateIpAddress 实例上绑定网卡的私网IP地址。
    // 负载均衡实例的`ipStackType`为`IPv6`时，此处填该实例网卡上的IPv6地址（公网或内网均可），且必须同时指定`instanceId`，不支持只填IP地址。
    // 同一实例的多个IP可分别作为后端服务器；同一IP在一个监听器下只能注册一次。
    PrivateIpAddress *string `json:"privateIpAddress,omitempty"`

    // Weight 后端服务修改后的转发权重。
    // 创建绑定服务器时默认值为100；修改时如果不指定，则不会修改。
    // 删除时不需要指定该参数。
    Weight *int `json:"weight,omitempty"`

    // Port 请求转发和健康检查的目标端口。
    // 如果为空，将跟随监听器端口配置。
    // 删除时不需要指定该参数。
    // 如果监听器转发模式为`DR`、监听器端口为全端口（0）或监听多个端口，不支持指定目标端口，必须跟随监听器端口。
    Port *int `json:"port,omitempty"`

}

type RegisterBackendResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyBackendRequest 
type ModifyBackendRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡监听器的ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

    // BackendServers 要修改的后端服务器集合。
    BackendServers []*BackendServer `json:"backendServers,omitempty"`

}

type ModifyBackendResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeregisterBackendRequest 
type DeregisterBackendRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡监听器ID。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

    // BackendServers 要删除的后端服务器列表。
    BackendServers []*BackendServer `json:"backendServers,omitempty"`

}

type DeregisterBackendResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeBackendHealthRequest 
type DescribeBackendHealthRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例ID。
    // 可通过调用 **DescribeLoadBalancers** 获取。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // ListenerId 负载均衡监听器的ID。
    // 如果未指定，则查询所有后端。
    // 可通过调用 **DescribeListeners** 获取。
    ListenerId *string `json:"listenerId,omitempty"`

}

type DescribeBackendHealthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBackendHealthResponseParams `json:"response,omitempty"`

}

// DescribeBackendHealthResponseParams 
type DescribeBackendHealthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Backends 负载均衡的后端服务器状态。
    Backends []*ListenerBackendHealth `json:"backends,omitempty"`

}

// ListenerBackendHealth 描述监听器后端服务器的健康检查。
type ListenerBackendHealth struct {

    // HealthStatus 后端服务健康检查状态。
    HealthStatus *string `json:"healthStatus,omitempty"`

    // HealthStatusDetail 后端服务健康检查对应端口的健康检查状态。
    // 当`healthStatus`为`Close` 或 `Unknown`时，无详情信息。
    HealthStatusDetail []*BackendHealthStatusDetail `json:"healthStatusDetail,omitempty"`

    // InstanceId 实例ID。
    // 可通过调用 **zec:DescribeInstances** 从返回的instanceId字段获取。
    // 后端为其他账号的实例时为空，此时通过`nicId`识别。
    InstanceId *string `json:"instanceId,omitempty"`

    // PrivateIpAddress 实例上绑定网卡的私网IP地址。
    // 负载均衡实例的`ipStackType`为`IPv6`时，返回的是该实例网卡上的IPv6地址。
    PrivateIpAddress *string `json:"privateIpAddress,omitempty"`

    // NicId 后端IP所在网卡的ID。
    // 仅当后端为其他账号的实例时返回，可通过调用 **zec:DescribeNetworkInterfaces** 查询该网卡。
    NicId *string `json:"nicId,omitempty"`

    // Weight 后端服务修改后的转发权重。
    // 创建绑定服务器时默认值为100；修改时如果不指定，则不会修改。
    // 删除时不需要指定该参数。
    Weight *int `json:"weight,omitempty"`

    // BackendPort 请求转发和健康检查的目标端口。
    // 如果为空，将跟随监听器端口配置。
    // 删除时不需要指定该参数。
    BackendPort *int `json:"backendPort,omitempty"`

    // ListenerId 负载均衡监听器ID。
    ListenerId *string `json:"listenerId,omitempty"`

    // ListenerName 监听器的名称。
    ListenerName *string `json:"listenerName,omitempty"`

    // Protocol 监听器协议。
    Protocol *string `json:"protocol,omitempty"`

    // ListenerPort 监听器端口。
    // 多个端口使用半角逗号（,）分隔。
    // 当端口是范围时用`-`连接，例如：10000-10005。
    ListenerPort *string `json:"listenerPort,omitempty"`

}

// BackendHealthStatusDetail 描述后端服务器的健康检查状态信息。
type BackendHealthStatusDetail struct {

    // Port 后端服务器的端口。
    Port *int `json:"port,omitempty"`

    // HealthStatus 健康检查的状态。
    HealthStatus *string `json:"healthStatus,omitempty"`

}

