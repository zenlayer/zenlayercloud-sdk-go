package sdn

import "github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"


// DescribeDatacentersRequest 
type DescribeDatacentersRequest struct {
    *common.BaseRequest

    // DcIds 数据中心ID列表。
    DcIds []string `json:"dcIds,omitempty"`

    // IsPortAvailable 筛选是否支持新建数据中心端口的 DC（true：支持，false：不支持）。
    IsPortAvailable *bool `json:"isPortAvailable,omitempty"`

}

type DescribeDatacentersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDatacentersResponseParams `json:"response,omitempty"`

}

// DescribeDatacentersResponseParams 
type DescribeDatacentersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DcSet 结果集。
    DcSet []*DataCenterAssemble `json:"dcSet,omitempty"`

}

// DataCenterAssemble 描述数据中心的基本信息，包括位置、坐标及数据中心端口可用带宽等。
type DataCenterAssemble struct {

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // DcName 数据中心名称。
    DcName *string `json:"dcName,omitempty"`

    // DcAddress 数据中心地址。
    DcAddress *string `json:"dcAddress,omitempty"`

    // CityName 所在城市名称。
    CityName *string `json:"cityName,omitempty"`

    // CountryName 所在国家名称。
    CountryName *string `json:"countryName,omitempty"`

    // AreaName 所在大区名称。
    AreaName *string `json:"areaName,omitempty"`

    // Latitude 纬度。
    Latitude *float64 `json:"latitude,omitempty"`

    // Longitude 经度。
    Longitude *float64 `json:"longitude,omitempty"`

    // IsPortAvailable 是否支持新建数据中心端口。
    IsPortAvailable *bool `json:"isPortAvailable,omitempty"`

    // AvailableBandwidth 可用带宽（Mbps）。
    AvailableBandwidth *int `json:"availableBandwidth,omitempty"`

    // RegionId 节点 ID。
    RegionId *string `json:"regionId,omitempty"`

    // DcType 数据中心类型。
    // 可能的值：<br/>ZENLAYER：Zenlayer 数据中心。
    // <br/>EXTENDED：扩展数据中心。
    // <br/>PARTNER：合作伙伴数据中心。
    // <br/>THIRD_PARTY：其它第三方数据中心。
    DcType *string `json:"dcType,omitempty"`

    // Partner 数据中心所属合作伙伴。
    // Zenlayer 数据中心为 Zenlayer。
    Partner *string `json:"partner,omitempty"`

}

// DescribeVirtualEdgeDatacentersRequest 
type DescribeVirtualEdgeDatacentersRequest struct {
    *common.BaseRequest

    // PrimaryDcId 主数据中心 ID。
    // IPSec 接入类型且需要高可用时，用于过滤可用备机房。
    PrimaryDcId *string `json:"primaryDcId,omitempty"`

}

type DescribeVirtualEdgeDatacentersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVirtualEdgeDatacentersResponseParams `json:"response,omitempty"`

}

// DescribeVirtualEdgeDatacentersResponseParams 
type DescribeVirtualEdgeDatacentersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DcSet 结果集。
    DcSet []*DataCenterAssemble `json:"dcSet,omitempty"`

}

// DescribeBorderGatewayDatacentersRequest 
type DescribeBorderGatewayDatacentersRequest struct {
    *common.BaseRequest

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // RegionId 节点 ID。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeBorderGatewayDatacentersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBorderGatewayDatacentersResponseParams `json:"response,omitempty"`

}

// DescribeBorderGatewayDatacentersResponseParams 
type DescribeBorderGatewayDatacentersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DcSet 结果集。
    DcSet []*DataCenterAssemble `json:"dcSet,omitempty"`

}

// DescribeVPCDatacentersRequest 
type DescribeVPCDatacentersRequest struct {
    *common.BaseRequest

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // RegionId VPC 的节点 ID。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeVPCDatacentersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVPCDatacentersResponseParams `json:"response,omitempty"`

}

// DescribeVPCDatacentersResponseParams 
type DescribeVPCDatacentersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DcSet 结果集。
    DcSet []*DataCenterAssemble `json:"dcSet,omitempty"`

}

// DescribeDatacentersWithServiceRequest 
type DescribeDatacentersWithServiceRequest struct {
    *common.BaseRequest

    // CloudRegionId 公有云区域 ID。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // ServiceType 服务类型。
    ServiceType *string `json:"serviceType,omitempty"`

}

type DescribeDatacentersWithServiceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDatacentersWithServiceResponseParams `json:"response,omitempty"`

}

// DescribeDatacentersWithServiceResponseParams 
type DescribeDatacentersWithServiceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DcSet 结果集。
    DcSet []*DataCenterWithServiceResponse `json:"dcSet,omitempty"`

}

// DataCenterWithServiceResponse 带服务类型信息的数据中心详情。
type DataCenterWithServiceResponse struct {

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // DcName 数据中心名称。
    DcName *string `json:"dcName,omitempty"`

    // DcAddress 数据中心地址。
    DcAddress *string `json:"dcAddress,omitempty"`

    // CityName 所在城市名称。
    CityName *string `json:"cityName,omitempty"`

    // CountryName 所在国家名称。
    CountryName *string `json:"countryName,omitempty"`

    // AreaName 所在大区名称。
    AreaName *string `json:"areaName,omitempty"`

    // Latitude 纬度。
    Latitude *float64 `json:"latitude,omitempty"`

    // Longitude 经度。
    Longitude *float64 `json:"longitude,omitempty"`

    // CloudRegionId 公有云区域 ID。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // ServiceTypes 支持的服务类型集合。
    ServiceTypes []string `json:"serviceTypes,omitempty"`

    // DcType 数据中心类型。
    // 可能的值：<br/>ZENLAYER：Zenlayer 数据中心。
    // <br/>EXTENDED：扩展数据中心。
    // <br/>PARTNER：合作伙伴数据中心。
    // <br/>THIRD_PARTY：其它第三方数据中心。
    DcType *string `json:"dcType,omitempty"`

    // Partner 数据中心所属合作伙伴。
    // Zenlayer 数据中心为 Zenlayer。
    Partner *string `json:"partner,omitempty"`

}

// QueryCloudOnrampPriceRequest 
type QueryCloudOnrampPriceRequest struct {
    *common.BaseRequest

    // CloudType 云连接类型。
    // 可选值：AWS | TENCENT | GOOGLE | ALI_CLOUD | AZURE | HUAWEI_CLOUD。
    CloudType *string `json:"cloudType,omitempty"`

    // DcId 云连接的数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // BandwidthMbps 云连接的最大带宽限制。
    // 默认值是10，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // VlanId VLAN ID。
    VlanId *int `json:"vlanId,omitempty"`

    // CloudRegionId 公有云区域ID。
    // Google云无需传参。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

}

type QueryCloudOnrampPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryCloudOnrampPriceResponseParams `json:"response,omitempty"`

}

// QueryCloudOnrampPriceResponseParams 
type QueryCloudOnrampPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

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

// QueryDataCenterPortPriceRequest 
type QueryDataCenterPortPriceRequest struct {
    *common.BaseRequest

    // DcId 数据中心ID。
    // 具体取值可通过调用接口**DescribeDataCenters**来获得最新的数据中心列表。
    DcId *string `json:"dcId,omitempty"`

    // PortType 数据中心端口规格。
    // 具体取值可通过调用接口**DescribeDataCenterPortPrice**来获得最新的数据中心端口规格表。
    PortType *string `json:"portType,omitempty"`

    // BuildCrossConnectWithAssisted 是否需要Zenlayer协助建设交叉连接。
    // 如果选择true，则价格将包含交叉连接的跳线费用，以及一次性建设费。
    // 默认值为false，即用户需要自行建设交叉连接。
    BuildCrossConnectWithAssisted *bool `json:"buildCrossConnectWithAssisted,omitempty"`

}

type QueryDataCenterPortPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryDataCenterPortPriceResponseParams `json:"response,omitempty"`

}

// QueryDataCenterPortPriceResponseParams 
type QueryDataCenterPortPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CrossConnectPrice 交叉连接价格。
    // 如果当前数据中心不支持Zenlayer协助建设交叉连接，则该值为null。
    CrossConnectPrice *PriceItem `json:"crossConnectPrice,omitempty"`

    // CrossConnectOneTimeConstructionPrice 交叉连接一次性建设费。
    // 如果当前数据中心不支持Zenlayer协助建设交叉连接，则该值为null。
    CrossConnectOneTimeConstructionPrice *PriceItem `json:"crossConnectOneTimeConstructionPrice,omitempty"`

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// QueryDataCenterPortPricesRequest 
type QueryDataCenterPortPricesRequest struct {
    *common.BaseRequest

    // DcIds 数据中心ID列表。
    // 具体取值可通过调用接口**DescribeDataCenters**来获得最新的数据中心列表。
    // 最多支持100个ID查询。
    DcIds []string `json:"dcIds,omitempty"`

    // PortType 数据中心端口规格。
    // 具体取值可通过调用接口**DescribeDataCenterPortPrice**来获得最新的数据中心端口规格表。
    PortType *string `json:"portType,omitempty"`

    // BuildCrossConnectWithAssisted 是否需要Zenlayer协助建设交叉连接。
    // 如果选择true，则价格将包含交叉连接的跳线费用，以及一次性建设费。
    // 默认值为false，即用户需要自行建设交叉连接。
    BuildCrossConnectWithAssisted *bool `json:"buildCrossConnectWithAssisted,omitempty"`

}

type QueryDataCenterPortPricesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryDataCenterPortPricesResponseParams `json:"response,omitempty"`

}

// QueryDataCenterPortPricesResponseParams 
type QueryDataCenterPortPricesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Prices 数据中心端口价格列表。
    Prices []*DatacenterPortPrice `json:"prices,omitempty"`

}

// DatacenterPortPrice 描述数据中心端口的价格信息。
type DatacenterPortPrice struct {

    // CrossConnectPrice 交叉连接价格。
    // 如果当前数据中心不支持Zenlayer协助建设交叉连接，则该值为null。
    CrossConnectPrice *PriceItem `json:"crossConnectPrice,omitempty"`

    // CrossConnectOneTimeConstructionPrice 交叉连接一次性建设费。
    // 如果当前数据中心不支持Zenlayer协助建设交叉连接，则该值为null。
    CrossConnectOneTimeConstructionPrice *PriceItem `json:"crossConnectOneTimeConstructionPrice,omitempty"`

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// QueryPrivateConnectPriceRequest 
type QueryPrivateConnectPriceRequest struct {
    *common.BaseRequest

    // InternetType 网络计费类型。
    // 默认值为ByBandwidth。
    InternetType *string `json:"internetType,omitempty"`

    // BandwidthMbps 二层网络专线的最大带宽限制。
    // 默认值是10，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // EndpointA 二层网络专线A端连接点信息。
    EndpointA *PrivateConnectEndpointInfo `json:"endpointA,omitempty"`

    // EndpointZ 二层网络专线Z端连接点信息。
    EndpointZ *PrivateConnectEndpointInfo `json:"endpointZ,omitempty"`

}

// PrivateConnectEndpointInfo 二层网络专线的连接点信息。根据连接点的类型不同，连接点的参数也是不同的。
type PrivateConnectEndpointInfo struct {

    // DcId 数据中心ID。
    // 具体取值可通过调用接口**DescribeDataCenters**来获得最新的数据中心列表。
    DcId *string `json:"dcId,omitempty"`

    // CloudType 云连接类型。
    CloudType *string `json:"cloudType,omitempty"`

    // BandwidthMbps 云连接的最大带宽限制。
    // 默认值是10，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // VlanId VLAN ID。
    VlanId *int `json:"vlanId,omitempty"`

    // CloudRegionId 公有云区域ID。
    // Google云无需传参。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // PortType 数据中心端口规格。
    // 具体取值可通过调用接口**DescribeDataCenterPortPrice**来获得最新的数据中心端口规格表。
    PortType *string `json:"portType,omitempty"`

    // BuildCrossConnectWithAssisted 是否需要Zenlayer协助建设交叉连接。
    // 如果选择true，则价格将包含交叉连接的跳线费用，以及一次性建设费。
    // 默认值为false，即用户需要自行建设交叉连接。
    BuildCrossConnectWithAssisted *bool `json:"buildCrossConnectWithAssisted,omitempty"`

}

type QueryPrivateConnectPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryPrivateConnectPriceResponseParams `json:"response,omitempty"`

}

// QueryPrivateConnectPriceResponseParams 
type QueryPrivateConnectPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EndpointAPrice 二层网络专线A端连接点价格信息。
    EndpointAPrice *PrivateConnectEndpointPrice `json:"endpointAPrice,omitempty"`

    // EndpointZPrice 二层网络专线Z端连接点价格信息。
    EndpointZPrice *PrivateConnectEndpointPrice `json:"endpointZPrice,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// PrivateConnectEndpointPrice 描述二层网络专线连接点的价格信息。
type PrivateConnectEndpointPrice struct {

    // CrossConnectPrice 交叉连接价格。
    // 连接点类型为数据中心端口并且该数据中心支持Zenlayer协助建设交叉连接时有值。
    CrossConnectPrice *PriceItem `json:"crossConnectPrice,omitempty"`

    // CrossConnectOneTimeConstructionPrice 交叉连接一次性建设费。
    // 连接点类型为数据中心端口并且该数据中心支持Zenlayer协助建设交叉连接时有值。
    CrossConnectOneTimeConstructionPrice *PriceItem `json:"crossConnectOneTimeConstructionPrice,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// QueryPrivateConnectBandwidthPriceRequest 
type QueryPrivateConnectBandwidthPriceRequest struct {
    *common.BaseRequest

    // SourceDcId 二层网络其中一端接入点的数据中心ID。
    SourceDcId *string `json:"sourceDcId,omitempty"`

    // DestinationDcId 二层网络另外一端接入点的数据中心ID。
    DestinationDcId *string `json:"destinationDcId,omitempty"`

    // InternetType 网络计费类型。
    // 默认值为ByBandwidth。
    InternetType *string `json:"internetType,omitempty"`

    // BandwidthMbps 二层网络专线的最大带宽限制。
    // 默认值是10，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // ServiceLevel 二层网络专线服务等级。
    // 默认值为SINGLE_PROTECTED。
    ServiceLevel *string `json:"serviceLevel,omitempty"`

}

type QueryPrivateConnectBandwidthPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryPrivateConnectBandwidthPriceResponseParams `json:"response,omitempty"`

}

// QueryPrivateConnectBandwidthPriceResponseParams 
type QueryPrivateConnectBandwidthPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// QueryCloudRouterBandwidthPriceRequest 
type QueryCloudRouterBandwidthPriceRequest struct {
    *common.BaseRequest

    // DcId 三层网络骨干网的数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // BandwidthMbps 三层网络的最大带宽限制。
    // 默认值是10，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

}

type QueryCloudRouterBandwidthPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *QueryCloudRouterBandwidthPriceResponseParams `json:"response,omitempty"`

}

// QueryCloudRouterBandwidthPriceResponseParams 
type QueryCloudRouterBandwidthPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Stock 可用库存数量。
    Stock *int `json:"stock,omitempty"`

}

// CreatePortRequest 
type CreatePortRequest struct {
    *common.BaseRequest

    // DcId 数据中心ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    DcId *string `json:"dcId,omitempty"`

    // PortName 数据中心端口名称。
    // 不超过 255 字符，建议使用数据中心四字码+数据中心端口规格。
    PortName *string `json:"portName,omitempty"`

    // PortRemarks 数据中心端口备注信息。
    // 不超过 255 字符。
    PortRemarks *string `json:"portRemarks,omitempty"`

    // PortType 数据中心端口规格。
    // 可通过 **DescribeDataCenterPortPrice** 接口获取，取值：1G | 10G | 40G | 100G | 400G。
    PortType *string `json:"portType,omitempty"`

    // BusinessEntityName 商业实体名称。
    // 用于 LOA 抬头。
    // 合作伙伴数据中心的 LOA 由合作伙伴出具，此字段不生效。
    BusinessEntityName *string `json:"businessEntityName,omitempty"`

    // MarketingOptions 市场营销活动相关信息。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建数据中心端口时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // LagName 新建 LAG 的名称。
    // 传入后新建一个 LAG，新端口作为其首个成员。
    LagName *string `json:"lagName,omitempty"`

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

// Tag 描述一个标签键值对的信息。
type Tag struct {

    // Key 标签键。
    // 长度限制：1～64个字符。
    Key *string `json:"key,omitempty"`

    // Value 标签值。
    // 长度限制：1～64个字符。
    Value *string `json:"value,omitempty"`

}

type CreatePortResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreatePortResponseParams `json:"response,omitempty"`

}

// CreatePortResponseParams 
type CreatePortResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 创建数据中心端口产生的订单号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // PortId 创建成功的数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

    // LagId 新建的 LAG ID。
    // 仅传入 `lagName` 时返回。
    LagId *string `json:"lagId,omitempty"`

}

// DestroyPortRequest 
type DestroyPortRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

}

type DestroyPortResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// TerminatePortRequest 
type TerminatePortRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

}

type TerminatePortResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewPortRequest 
type RenewPortRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    // 仅数据中心端口状态为 RECYCLED 时可恢复。
    PortId *string `json:"portId,omitempty"`

}

type RenewPortResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyPortAttributeRequest 
type ModifyPortAttributeRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PortName 数据中心端口名称。
    // 最长 255 字符，建议使用数据中心四字码+数据中心端口规格。
    PortName *string `json:"portName,omitempty"`

    // PortRemarks 数据中心端口备注信息。
    // 最长 255 字符。
    PortRemarks *string `json:"portRemarks,omitempty"`

    // BusinessEntityName 商业实体名称。
    // 用于 LOA 抬头。
    // 仅在数据中心端口 LOA 上传前可修改，已上传则不支持修改。
    BusinessEntityName *string `json:"businessEntityName,omitempty"`

}

type ModifyPortAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribePortsRequest 
type DescribePortsRequest struct {
    *common.BaseRequest

    // PageSize 每页数量。
    // 取值范围 1-1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 页码。
    // 从 1 开始。
    PageNum *int `json:"pageNum,omitempty"`

    // PortIds 数据中心端口 ID 列表。
    // 最大支持长度为 100。
    PortIds []string `json:"portIds,omitempty"`

    // PortName 数据中心端口名称。
    // 最长不超过 255 个字符，支持模糊匹配、忽略大小写。
    PortName *string `json:"portName,omitempty"`

    // DcId 数据中心ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    DcId *string `json:"dcId,omitempty"`

    // CityName 城市名称。
    // 最长不超过 64 个字符，支持模糊匹配、忽略大小写。
    CityName *string `json:"cityName,omitempty"`

    // LagIds LAG ID 列表。
    // 传入后只返回归属于这些 LAG 的成员口，最大支持长度为 100。
    LagIds []string `json:"lagIds,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则返回该用户可见的所有资源组内的数据中心端口。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribePortsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePortsResponseParams `json:"response,omitempty"`

}

// DescribePortsResponseParams 
type DescribePortsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 数据中心端口列表结果集。
    DataSet []*PortInfo `json:"dataSet,omitempty"`

}

// PortInfo 描述数据中心端口的详细信息。
type PortInfo struct {

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PortName 数据中心端口名称。
    PortName *string `json:"portName,omitempty"`

    // PortRemarks 数据中心端口备注信息。
    PortRemarks *string `json:"portRemarks,omitempty"`

    // PortType 数据中心端口规格。
    PortType *string `json:"portType,omitempty"`

    // PortMode 数据中心端口模式。
    // LAG 表示该记录是一个 LAG，其 `portId` 即 LAG ID，可直接用于创建业务。
    PortMode *string `json:"portMode,omitempty"`

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // DcName 数据中心名称。
    DcName *string `json:"dcName,omitempty"`

    // CityName 城市名称。
    CityName *string `json:"cityName,omitempty"`

    // AreaName 所在大区名称。
    AreaName *string `json:"areaName,omitempty"`

    // BusinessEntityName 商业实体名称。
    // 用于 LOA 抬头。
    BusinessEntityName *string `json:"businessEntityName,omitempty"`

    // ConnectionStatus 数据中心端口连接状态。
    ConnectionStatus *string `json:"connectionStatus,omitempty"`

    // PortStatus 数据中心端口业务状态。
    PortStatus *string `json:"portStatus,omitempty"`

    // LoaStatus LOA 状态。
    LoaStatus *string `json:"loaStatus,omitempty"`

    // LoaDownloadUrl LOA 下载地址。
    LoaDownloadUrl *string `json:"loaDownloadUrl,omitempty"`

    // CreatedTime 创建时间。
    CreatedTime *string `json:"createdTime,omitempty"`

    // ExpiredTime 到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // Period 购买时长。
    // 单位月。
    Period *int `json:"period,omitempty"`

    // IsCreateBusinessAllowed 是否允许在该数据中心端口上开通业务。
    IsCreateBusinessAllowed *bool `json:"isCreateBusinessAllowed,omitempty"`

    // Tags 数据中心端口关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // Lag 数据中心端口归属的 LAG。
    // 端口未加入 LAG 时为空。
    // 端口加入 LAG 后只能使用该 LAG 创建业务，不能再单独使用 LAG 的成员口创建业务。
    Lag *LagInfo `json:"lag,omitempty"`

    // PartnerDc 合作伙伴数据中心端口的交付与计费信息。
    // 仅端口位于合作伙伴数据中心时返回。
    PartnerDc *PartnerDcPortInfo `json:"partnerDc,omitempty"`

}

// Tags 描述资源关联的标签信息。
type Tags struct {

    // Tags 标签对列表。
    Tags []*Tag `json:"tags,omitempty"`

}

// LagInfo 数据中心端口归属的 LAG 信息。
type LagInfo struct {

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // LagName LAG 名称。
    LagName *string `json:"lagName,omitempty"`

}

// PartnerDcPortInfo 合作伙伴数据中心端口的交付与计费信息。
type PartnerDcPortInfo struct {

    // Partner 交付该端口的合作伙伴。
    Partner *string `json:"partner,omitempty"`

    // Status 交付状态。
    Status *string `json:"status,omitempty"`

    // LoaIssuedTime 合作伙伴出具 LOA 的时间。
    // LOA 未出具时为空。
    LoaIssuedTime *string `json:"loaIssuedTime,omitempty"`

    // FreePeriodEndTime 免费对接期截止时间。
    // 端口在此之前 Up 则从 Up 时开始计费，否则从此时开始计费。
    // LOA 未出具时为空。
    FreePeriodEndTime *string `json:"freePeriodEndTime,omitempty"`

    // BillBeginTime 计费开始时间。
    // 尚未开始计费时为空。
    BillBeginTime *string `json:"billBeginTime,omitempty"`

    // BillBeginReason 开始计费的原因。
    // 尚未开始计费时为空。
    BillBeginReason *string `json:"billBeginReason,omitempty"`

}

// DescribeDataCenterPortPriceRequest 
type DescribeDataCenterPortPriceRequest struct {
    *common.BaseRequest

    // DcId 数据中心ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    DcId *string `json:"dcId,omitempty"`

}

type DescribeDataCenterPortPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDataCenterPortPriceResponseParams `json:"response,omitempty"`

}

// DescribeDataCenterPortPriceResponseParams 
type DescribeDataCenterPortPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PortPriceSet 在售数据中心端口类型及价格结果集。
    PortPriceSet []*PortPrice `json:"portPriceSet,omitempty"`

}

// PortPrice 描述数据中心端口的类型、类别及价格信息。
type PortPrice struct {

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // PortType 数据中心端口规格。
    PortType *string `json:"portType,omitempty"`

    // PortCategory 数据中心端口类别。
    PortCategory *string `json:"portCategory,omitempty"`

    // PortPrice 数据中心端口价格信息。
    PortPrice *PriceItem `json:"portPrice,omitempty"`

    // Stock 库存数量。
    Stock *int `json:"stock,omitempty"`

}

// DescribePortTrafficRequest 
type DescribePortTrafficRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 标准 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 标准 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒，可选值：20、40、60、120、300、900。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribePortTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePortTrafficResponseParams `json:"response,omitempty"`

}

// DescribePortTrafficResponseParams 
type DescribePortTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 流量明细数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入方向 95 峰值流量。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向平均流量。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向最大流量。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向最小流量。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出方向 95 峰值流量。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向平均流量。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向最大流量。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向最小流量。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 流量单位。
    // 如 bps。
    Unit *string `json:"unit,omitempty"`

}

// TrafficData 描述带宽的数据点信息。
type TrafficData struct {

    // InternetRX 入方向带宽值。
    // 单位：bps。
    InternetRX *int64 `json:"internetRX,omitempty"`

    // InternetTX 出方向带宽值。
    // 单位：bps。
    InternetTX *int64 `json:"internetTX,omitempty"`

    // Time 数据时间。
    // 按照ISO8601标准表示，并且使用UTC时间。
    // 格式为：YYYY-MM-ddTHH:mm:ssZ。
    Time *string `json:"time,omitempty"`

}

// DescribePortUsableVlanRequest 
type DescribePortUsableVlanRequest struct {
    *common.BaseRequest

    // PortId 数据中心端口 ID。
    // 数据中心端口或数据中心至少传一个。
    PortId *string `json:"portId,omitempty"`

    // DcId 数据中心ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    // 数据中心端口或数据中心至少传一个。
    DcId *string `json:"dcId,omitempty"`

}

type DescribePortUsableVlanResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePortUsableVlanResponseParams `json:"response,omitempty"`

}

// DescribePortUsableVlanResponseParams 
type DescribePortUsableVlanResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // InuseVlanList 占用中的 VLAN 列表。
    InuseVlanList []int `json:"inuseVlanList,omitempty"`

}

// DescribeGoogleVlanUsageRequest 
type DescribeGoogleVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeGoogleVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeGoogleVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeGoogleVlanUsageResponseParams 
type DescribeGoogleVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeTencentVlanUsageRequest 
type DescribeTencentVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeTencentVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeTencentVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeTencentVlanUsageResponseParams 
type DescribeTencentVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeAliCloudVlanUsageRequest 
type DescribeAliCloudVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeAliCloudVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAliCloudVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeAliCloudVlanUsageResponseParams 
type DescribeAliCloudVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeHuaweiCloudVlanUsageRequest 
type DescribeHuaweiCloudVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeHuaweiCloudVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeHuaweiCloudVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeHuaweiCloudVlanUsageResponseParams 
type DescribeHuaweiCloudVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeAzureVlanUsageRequest 
type DescribeAzureVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeAzureVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAzureVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeAzureVlanUsageResponseParams 
type DescribeAzureVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeOracleVlanUsageRequest 
type DescribeOracleVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeOracleVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeOracleVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeOracleVlanUsageResponseParams 
type DescribeOracleVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeBytePlusVlanUsageRequest 
type DescribeBytePlusVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeBytePlusVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBytePlusVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeBytePlusVlanUsageResponseParams 
type DescribeBytePlusVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// ModifyCloudBandwidthRequest 
type ModifyCloudBandwidthRequest struct {
    *common.BaseRequest

    // CloudPortId 需要修改的云连接 ID。
    CloudPortId *string `json:"cloudPortId,omitempty"`

    // BandwidthMbps 需要修改的带宽限速。
    // 单位 Mbps，需匹配可用带宽阶梯。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

}

type ModifyCloudBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeCloudAvailableBandwidthTiersRequest 
type DescribeCloudAvailableBandwidthTiersRequest struct {
    *common.BaseRequest

    // CloudType 云连接类型（AWS、TENCENT、GOOGLE、AZURE、ALI_CLOUD、HUAWEI_CLOUD、BYTE_PLUS、ORACLE）。
    CloudType *string `json:"cloudType,omitempty"`

    // CloudRegionId 公有云区域 ID（Google 云无需传参）。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // DcId 连接云接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // VlanId VLAN ID。
    VlanId *int `json:"vlanId,omitempty"`

    // CloudPortId 云连接 ID。
    // 修改云连接带宽限速时使用，传入后其他参数将被忽略。
    CloudPortId *string `json:"cloudPortId,omitempty"`

    // CloudAccountId 云平台账号（Google 为 Pairing Key，Azure 为 Service Key）。
    CloudAccountId *string `json:"cloudAccountId,omitempty"`

    // ZoneColor 可用区标识。
    ZoneColor *string `json:"zoneColor,omitempty"`

}

type DescribeCloudAvailableBandwidthTiersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudAvailableBandwidthTiersResponseParams `json:"response,omitempty"`

}

// DescribeCloudAvailableBandwidthTiersResponseParams 
type DescribeCloudAvailableBandwidthTiersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // AvailableBandwidthTiers 云连接可用的带宽阶梯列表。
    AvailableBandwidthTiers []int `json:"availableBandwidthTiers,omitempty"`

}

// DescribeAWSRegionsRequest 
type DescribeAWSRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeAWSRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAWSRegionsResponseParams `json:"response,omitempty"`

}

// DescribeAWSRegionsResponseParams 
type DescribeAWSRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// CloudRegion 描述公有云接入区域及其支持的产品、高可用类型信息。
type CloudRegion struct {

    // CloudRegionId 公有云区域 ID。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // DataCenter 接入点数据中心信息。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // Products 该区域支持的产品列表：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Products []string `json:"products,omitempty"`

    // HaTypes 该区域支持的高可用类型列表。
    HaTypes []*HaTypeInfo `json:"haTypes,omitempty"`

}

// DatacenterInfo 数据中心的基本信息。
type DatacenterInfo struct {

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // DcName 数据中心名称。
    DcName *string `json:"dcName,omitempty"`

    // DcAddress 数据中心地址。
    DcAddress *string `json:"dcAddress,omitempty"`

    // CityName 数据中心所在城市名称。
    CityName *string `json:"cityName,omitempty"`

    // CountryName 数据中心所在国家名称。
    CountryName *string `json:"countryName,omitempty"`

    // AreaName 数据中心所在区域名称。
    AreaName *string `json:"areaName,omitempty"`

    // Latitude 数据中心所在地纬度。
    Latitude *float64 `json:"latitude,omitempty"`

    // Longitude 数据中心所在地经度。
    Longitude *float64 `json:"longitude,omitempty"`

}

// HaTypeInfo 描述区域内某高可用类型及其使用情况。
type HaTypeInfo struct {

    // HaType 高可用类型。
    HaType *string `json:"haType,omitempty"`

    // IsUsed 该高可用类型是否已被使用。
    IsUsed *bool `json:"isUsed,omitempty"`

}

// DescribeTencentRegionsRequest 
type DescribeTencentRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeTencentRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeTencentRegionsResponseParams `json:"response,omitempty"`

}

// DescribeTencentRegionsResponseParams 
type DescribeTencentRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeGoogleRegionsRequest 
type DescribeGoogleRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

    // PairingKey Google 配对密钥。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeGoogleRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeGoogleRegionsResponseParams `json:"response,omitempty"`

}

// DescribeGoogleRegionsResponseParams 
type DescribeGoogleRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeAzureRegionsRequest 
type DescribeAzureRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

    // PairingKey Azure 配对密钥。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeAzureRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAzureRegionsResponseParams `json:"response,omitempty"`

}

// DescribeAzureRegionsResponseParams 
type DescribeAzureRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeOracleRegionsRequest 
type DescribeOracleRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

    // OcId Oracle 接入账号 ID。
    OcId *string `json:"ocId,omitempty"`

}

type DescribeOracleRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeOracleRegionsResponseParams `json:"response,omitempty"`

}

// DescribeOracleRegionsResponseParams 
type DescribeOracleRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeAliCloudRegionsRequest 
type DescribeAliCloudRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeAliCloudRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAliCloudRegionsResponseParams `json:"response,omitempty"`

}

// DescribeAliCloudRegionsResponseParams 
type DescribeAliCloudRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeHuaweiCloudRegionsRequest 
type DescribeHuaweiCloudRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeHuaweiCloudRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeHuaweiCloudRegionsResponseParams `json:"response,omitempty"`

}

// DescribeHuaweiCloudRegionsResponseParams 
type DescribeHuaweiCloudRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeBytePlusRegionsRequest 
type DescribeBytePlusRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeBytePlusRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBytePlusRegionsResponseParams `json:"response,omitempty"`

}

// DescribeBytePlusRegionsResponseParams 
type DescribeBytePlusRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribeAWSVlanUsageRequest 
type DescribeAWSVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeAWSVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAWSVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeAWSVlanUsageResponseParams 
type DescribeAWSVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeVolcengineVlanUsageRequest 
type DescribeVolcengineVlanUsageRequest struct {
    *common.BaseRequest

    // DcId 接入点的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // PairingKey 云平台配对密钥。
    // 用于按密钥查询对应接入点的 VLAN 使用情况。
    PairingKey *string `json:"pairingKey,omitempty"`

}

type DescribeVolcengineVlanUsageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVolcengineVlanUsageResponseParams `json:"response,omitempty"`

}

// DescribeVolcengineVlanUsageResponseParams 
type DescribeVolcengineVlanUsageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Start 可用的 VLAN 范围起始值。
    Start *int `json:"start,omitempty"`

    // End 可用的 VLAN 范围结束值。
    End *int `json:"end,omitempty"`

    // UsedVlans 已使用的 VLAN 列表。
    UsedVlans []int `json:"usedVlans,omitempty"`

}

// DescribeVolcengineRegionsRequest 
type DescribeVolcengineRegionsRequest struct {
    *common.BaseRequest

    // Product 筛选云节点支持的产品。
    // 可用值：PrivateConnect(二层网络)、CloudRouter(三层网络)。
    Product *string `json:"product,omitempty"`

}

type DescribeVolcengineRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVolcengineRegionsResponseParams `json:"response,omitempty"`

}

// DescribeVolcengineRegionsResponseParams 
type DescribeVolcengineRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRegions 接入点相关的区域信息列表。
    CloudRegions []*CloudRegion `json:"cloudRegions,omitempty"`

}

// DescribePrivateConnectAvailablePortsRequest 
type DescribePrivateConnectAvailablePortsRequest struct {
    *common.BaseRequest

    // PortIds 数据中心端口 ID 列表。
    // 用于按数据中心端口过滤。
    PortIds []string `json:"portIds,omitempty"`

    // DcId 数据中心 ID。
    // 用于按数据中心过滤。
    DcId *string `json:"dcId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribePrivateConnectAvailablePortsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePrivateConnectAvailablePortsResponseParams `json:"response,omitempty"`

}

// DescribePrivateConnectAvailablePortsResponseParams 
type DescribePrivateConnectAvailablePortsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据中心端口总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 可加入网络的数据中心端口列表。
    DataSet []*PortInfo `json:"dataSet,omitempty"`

}

// DescribePrivateConnectsRequest 
type DescribePrivateConnectsRequest struct {
    *common.BaseRequest

    // PrivateConnectIds 二层网络专线 ID 列表。
    // 最多支持 100 个 ID 查询。
    PrivateConnectIds []string `json:"privateConnectIds,omitempty"`

    // PrivateConnectName 二层网络专线名称。
    // 模糊匹配。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

    // ConnectivityStatus 连通性状态过滤。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // PrivateConnectStatus 二层网络专线业务状态过滤。
    PrivateConnectStatus *string `json:"privateConnectStatus,omitempty"`

    // EndpointTypes 连接点类型过滤。
    EndpointTypes []string `json:"endpointTypes,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则返回该用户可见的所有资源组内的二层网络专线。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribePrivateConnectsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePrivateConnectsResponseParams `json:"response,omitempty"`

}

// DescribePrivateConnectsResponseParams 
type DescribePrivateConnectsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的二层网络专线总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 二层网络专线列表。
    DataSet []*PrivateConnect `json:"dataSet,omitempty"`

}

// PrivateConnect 二层网络专线的详细信息。
type PrivateConnect struct {

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

    // PrivateConnectName 二层网络专线名称。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

    // ConnectivityStatus 连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // PrivateConnectStatus 二层网络专线业务状态。
    PrivateConnectStatus *string `json:"privateConnectStatus,omitempty"`

    // BandwidthMbps 最大带宽限制。
    // 单位：Mbps。
    BandwidthMbps *int64 `json:"bandwidthMbps,omitempty"`

    // ResourceGroupId 资源组 ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime 到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // RecycledTime 回收时间。
    RecycledTime *string `json:"recycledTime,omitempty"`

    // EndpointA 二层网络专线一端的连接点（A）。
    EndpointA *PrivateConnectEndpoint `json:"endpointA,omitempty"`

    // EndpointZ 二层网络专线另一端的连接点（Z）。
    EndpointZ *PrivateConnectEndpoint `json:"endpointZ,omitempty"`

    // Source 业务来源。
    Source *string `json:"source,omitempty"`

    // Tags 关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// PrivateConnectEndpoint 二层网络专线连接点的详细信息。
type PrivateConnectEndpoint struct {

    // EndpointId 连接点 ID。
    EndpointId *string `json:"endpointId,omitempty"`

    // EndpointName 连接点名称。
    EndpointName *string `json:"endpointName,omitempty"`

    // EndpointType 连接点类型。
    EndpointType *string `json:"endpointType,omitempty"`

    // ConnectivityStatus 连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // VlanId VLAN ID。
    VlanId *int `json:"vlanId,omitempty"`

    // DataCenter 数据中心信息。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // CloudRegionId 云地域 ID。
    // 连接点为云连接时返回。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // CloudAccountId 云账号 ID。
    // 连接点为云连接时返回。
    CloudAccountId *string `json:"cloudAccountId,omitempty"`

    // SharedChannelId 共享通道ID。
    // 公有云接入点对应的云侧连接标识，仅公有云类型接入点时有值。
    SharedChannelId *string `json:"sharedChannelId,omitempty"`

    // PartnerDcNni 合作对接信息。
    // 仅连接点为合作伙伴数据中心端口时返回。
    PartnerDcNni *PartnerDcNniInfo `json:"partnerDcNni,omitempty"`

}

// PartnerDcNniInfo 合作伙伴数据中心端口的合作对接信息。
type PartnerDcNniInfo struct {

    // Partner 所属合作伙伴。
    Partner *string `json:"partner,omitempty"`

    // ZenDc 合作对接点所在的数据中心 ID。
    ZenDc *string `json:"zenDc,omitempty"`

    // ZenDcName 合作对接点所在的数据中心名称。
    ZenDcName *string `json:"zenDcName,omitempty"`

    // CityName 合作对接点所在的城市名称。
    CityName *string `json:"cityName,omitempty"`

    // AvailabilityZone 合作对接点的可用区。
    AvailabilityZone *string `json:"availabilityZone,omitempty"`

    // PartnerLatency 合作伙伴段时延（合作伙伴提供的月度中位值）。
    // 单位：ms。
    // 合作伙伴未提供时为空。
    PartnerLatency *float64 `json:"partnerLatency,omitempty"`

    // PartnerSegmentStatus 合作伙伴段连通性状态。
    // 按合作伙伴连接的生命周期判断，链路中断不一定能及时反映。
    PartnerSegmentStatus *string `json:"partnerSegmentStatus,omitempty"`

}

// InquiryCreatePrivateConnectPriceRequest 
type InquiryCreatePrivateConnectPriceRequest struct {
    *common.BaseRequest

    // BandwidthMbps 二层网络专线最大带宽限制。
    // 默认为 1，单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // InternetType 网络计费方式。
    InternetType *string `json:"internetType,omitempty"`

    // CommitBandwidth 保底带宽。
    // 单位：Mbps。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // EndpointA 二层网络专线一端的连接点（A）。
    EndpointA *CreateEndpointParam `json:"endpointA,omitempty"`

    // EndpointZ 二层网络专线另一端的连接点（Z）。
    EndpointZ *CreateEndpointParam `json:"endpointZ,omitempty"`

}

// CreateEndpointParam 创建二层网络专线时连接点的参数。
type CreateEndpointParam struct {

    // PortId 数据中心端口 ID。
    // 连接点为数据中心端口时使用。
    PortId *string `json:"portId,omitempty"`

    // VlanId VLAN ID。
    VlanId *int `json:"vlanId,omitempty"`

    // CloudRegionId 云地域 ID。
    // 连接点为云连接时使用。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // CloudAccountId 云账号 ID。
    // 连接点为云连接时使用。
    CloudAccountId *string `json:"cloudAccountId,omitempty"`

    // HaType 云连接高可用类型。
    // 连接点为 Azure 云连接时必传，取值需为该数据中心实际支持的类型，可通过 `DescribeAzureRegions` 返回的 `haTypes` 获取。
    HaType *string `json:"haType,omitempty"`

    // CloudBandwidthMbps 云连接带宽限制。
    // 单位：Mbps。
    CloudBandwidthMbps *int `json:"cloudBandwidthMbps,omitempty"`

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // CloudType 云厂商类型。
    CloudType *string `json:"cloudType,omitempty"`

    // EndpointName 连接点名称。
    // 仅允许字母、数字和连字符。
    EndpointName *string `json:"endpointName,omitempty"`

    // PartnerDcNni 合作对接点。
    // 连接点为合作伙伴数据中心端口时使用。
    PartnerDcNni *PartnerDcNni `json:"partnerDcNni,omitempty"`

}

// PartnerDcNni 合作伙伴数据中心端口接入专线时使用的合作对接点。
type PartnerDcNni struct {

    // ZenDc 合作对接点所在的数据中心 ID。
    ZenDc *string `json:"zenDc,omitempty"`

    // AvailabilityZone 合作对接点的可用区。
    AvailabilityZone *string `json:"availabilityZone,omitempty"`

}

type InquiryCreatePrivateConnectPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryCreatePrivateConnectPriceResponseParams `json:"response,omitempty"`

}

// InquiryCreatePrivateConnectPriceResponseParams 
type InquiryCreatePrivateConnectPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PrivateConnectPrice 二层网络专线带宽价格。
    PrivateConnectPrice *PriceItem `json:"privateConnectPrice,omitempty"`

    // PrivateConnectBandwidth 二层网络专线带宽。
    PrivateConnectBandwidth *int `json:"privateConnectBandwidth,omitempty"`

    // EndpointAPrice A 端连接点的建设价格。
    EndpointAPrice *PriceItem `json:"endpointAPrice,omitempty"`

    // EndpointABandwidth A 端连接点带宽。
    EndpointABandwidth *int `json:"endpointABandwidth,omitempty"`

    // EndpointZPrice Z 端连接点的建设价格。
    EndpointZPrice *PriceItem `json:"endpointZPrice,omitempty"`

    // EndpointZBandwidth Z 端连接点带宽。
    EndpointZBandwidth *int `json:"endpointZBandwidth,omitempty"`

}

// CreatePrivateConnectRequest 
type CreatePrivateConnectRequest struct {
    *common.BaseRequest

    // PrivateConnectName 二层网络专线名称。
    // 长度不超过 255，默认为 private-connect-{当前时间戳}。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

    // BandwidthMbps 二层网络专线最大带宽限制。
    // 单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // EndpointA 二层网络专线一端的连接点（A）。
    EndpointA *CreateEndpointParam `json:"endpointA,omitempty"`

    // EndpointZ 二层网络专线另一端的连接点（Z）。
    EndpointZ *CreateEndpointParam `json:"endpointZ,omitempty"`

    // Tags 创建二层网络专线时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // MarketingOptions 市场营销活动相关信息。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

}

type CreatePrivateConnectResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreatePrivateConnectResponseParams `json:"response,omitempty"`

}

// CreatePrivateConnectResponseParams 
type CreatePrivateConnectResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 订单号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

}

// ModifyPrivateConnectsAttributeRequest 
type ModifyPrivateConnectsAttributeRequest struct {
    *common.BaseRequest

    // PrivateConnectIds 二层网络专线 ID 列表。
    // 数量不得超过 100。
    PrivateConnectIds []string `json:"privateConnectIds,omitempty"`

    // PrivateConnectName 二层网络专线名称。
    // 长度不得超过 255。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

}

type ModifyPrivateConnectsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyPrivateConnectBandwidthRequest 
type ModifyPrivateConnectBandwidthRequest struct {
    *common.BaseRequest

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

    // BandwidthMbps 需要修改的带宽限速。
    // 单位：Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

}

type ModifyPrivateConnectBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewPrivateConnectRequest 
type RenewPrivateConnectRequest struct {
    *common.BaseRequest

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

}

type RenewPrivateConnectResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeletePrivateConnectRequest 
type DeletePrivateConnectRequest struct {
    *common.BaseRequest

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

}

type DeletePrivateConnectResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DestroyPrivateConnectRequest 
type DestroyPrivateConnectRequest struct {
    *common.BaseRequest

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

}

type DestroyPrivateConnectResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribePrivateConnectTrafficRequest 
type DescribePrivateConnectTrafficRequest struct {
    *common.BaseRequest

    // PrivateConnectId 二层网络专线 ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 UTC 格式：YYYY-MM-DDThh:mm:ssZ，默认为当前时间。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒，可选值：20、40、60、120、300、900。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribePrivateConnectTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePrivateConnectTrafficResponseParams `json:"response,omitempty"`

}

// DescribePrivateConnectTrafficResponseParams 
type DescribePrivateConnectTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 流量明细数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入方向 95 峰值流量。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向平均流量。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向最大流量。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向最小流量。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出方向 95 峰值流量。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向平均流量。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向最大流量。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向最小流量。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 流量单位。
    // 如 bps。
    Unit *string `json:"unit,omitempty"`

}

// DescribePartnerDcNniCandidatesRequest 
type DescribePartnerDcNniCandidatesRequest struct {
    *common.BaseRequest

    // PortId 合作伙伴数据中心的端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PeerDcId 对端连接点所在的数据中心 ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    PeerDcId *string `json:"peerDcId,omitempty"`

    // Bandwidth 专线带宽。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type DescribePartnerDcNniCandidatesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePartnerDcNniCandidatesResponseParams `json:"response,omitempty"`

}

// DescribePartnerDcNniCandidatesResponseParams 
type DescribePartnerDcNniCandidatesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FeaturedCandidates 带标签的候选，1~5 个，第一个为推荐项。
    FeaturedCandidates []*PartnerDcNniCandidate `json:"featuredCandidates,omitempty"`

    // OtherCandidates 其余候选，按总时延升序。
    OtherCandidates []*PartnerDcNniCandidate `json:"otherCandidates,omitempty"`

}

// PartnerDcNniCandidate 合作对接点候选。
type PartnerDcNniCandidate struct {

    // ZenDc 合作对接点所在的数据中心 ID。
    // 创建专线时原样填入 partnerDcNni.zenDc。
    ZenDc *string `json:"zenDc,omitempty"`

    // ZenDcName 合作对接点所在的数据中心名称。
    ZenDcName *string `json:"zenDcName,omitempty"`

    // CityName 合作对接点所在的城市名称。
    CityName *string `json:"cityName,omitempty"`

    // AvailabilityZone 合作对接点的可用区。
    // 创建专线时原样填入 partnerDcNni.availabilityZone。
    AvailabilityZone *string `json:"availabilityZone,omitempty"`

    // Tags 标签，可能为空。
    // 可能的值：<br/>RECOMMENDED：推荐。
    // <br/>LOWEST_LATENCY：总时延最低。
    // <br/>LOWEST_PRICE：总价最低。
    // <br/>推荐项可能同时带有其他标签。
    Tags []string `json:"tags,omitempty"`

    // AvailableBandwidth 该合作对接点当前可用的最大带宽。
    // 单位：Mbps。
    AvailableBandwidth *int `json:"availableBandwidth,omitempty"`

    // PartnerLatency 合作伙伴段时延（合作伙伴提供的月度中位值）。
    // 单位：ms。
    // 合作伙伴未提供时为空。
    PartnerLatency *float64 `json:"partnerLatency,omitempty"`

    // BackboneLatency 骨干段时延，即合作对接点到对端数据中心的时延。
    // 单位：ms。
    BackboneLatency *float64 `json:"backboneLatency,omitempty"`

    // TotalLatency 总时延。
    // 单位：ms。
    TotalLatency *float64 `json:"totalLatency,omitempty"`

    // PrivateConnectPrice 二层网络专线带宽价格。
    // 对端为合作伙伴数据中心、按同城 Zenlayer 数据中心估算时可能为空。
    PrivateConnectPrice *PriceItem `json:"privateConnectPrice,omitempty"`

    // ConnectionPrice 合作伙伴连接价格。
    ConnectionPrice *PriceItem `json:"connectionPrice,omitempty"`

}

// DescribeCloudRouterAvailablePortsRequest 
type DescribeCloudRouterAvailablePortsRequest struct {
    *common.BaseRequest

    // PortIds 数据中心端口 ID 列表。
    // 用于按数据中心端口过滤。
    PortIds []string `json:"portIds,omitempty"`

    // DcId 数据中心 ID。
    // 用于按数据中心过滤。
    DcId *string `json:"dcId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeCloudRouterAvailablePortsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudRouterAvailablePortsResponseParams `json:"response,omitempty"`

}

// DescribeCloudRouterAvailablePortsResponseParams 
type DescribeCloudRouterAvailablePortsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据中心端口总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 可加入网络的数据中心端口列表。
    DataSet []*PortInfo `json:"dataSet,omitempty"`

}

// DescribeCloudRouterAvailableVpcsRequest 
type DescribeCloudRouterAvailableVpcsRequest struct {
    *common.BaseRequest

    // VpcId VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeCloudRouterAvailableVpcsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudRouterAvailableVpcsResponseParams `json:"response,omitempty"`

}

// DescribeCloudRouterAvailableVpcsResponseParams 
type DescribeCloudRouterAvailableVpcsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的 VPC 总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 可加入三层网络的 VPC 列表。
    DataSet []*CloudRouterAvailableVpc `json:"dataSet,omitempty"`

}

// CloudRouterAvailableVpc 可加入三层网络的 VPC 信息。
type CloudRouterAvailableVpc struct {

    // VpcId VPC 的 ID。
    VpcId *string `json:"vpcId,omitempty"`

    // VpcName VPC 的名称。
    VpcName *string `json:"vpcName,omitempty"`

    // DataCenter VPC 所在的数据中心信息。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // CidrBlock VPC 的 CIDR 网段。
    CidrBlock *string `json:"cidrBlock,omitempty"`

}

// CreateCloudRouterRequest 
type CreateCloudRouterRequest struct {
    *common.BaseRequest

    // CloudRouterName 三层网络的名称。
    // 长度不超过 255，不传则默认为 cloud-router-{时间戳}。
    CloudRouterName *string `json:"cloudRouterName,omitempty"`

    // CloudRouterDescription 三层网络的描述信息。
    // 长度不超过 255。
    CloudRouterDescription *string `json:"cloudRouterDescription,omitempty"`

    // EdgePoints 边缘连接点信息。
    // 至少需要 2 个连接点。
    EdgePoints []*CreateCloudRouterEdgePoint `json:"edgePoints,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // MarketingOptions 市场营销活动相关信息。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建三层网络时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

// CreateCloudRouterEdgePoint 创建三层网络边缘连接点的配置信息。
type CreateCloudRouterEdgePoint struct {

    // EdgePointName 连接点的名称。
    // 仅支持字母、数字和短横线，长度不超过 100 字符。
    EdgePointName *string `json:"edgePointName,omitempty"`

    // VpcId VPC 连接点的 VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // ZbgId ZBG 连接点的 ZBG ID。
    ZbgId *string `json:"zbgId,omitempty"`

    // PortId 数据中心端口连接点的端口 ID。
    PortId *string `json:"portId,omitempty"`

    // CloudType 云连接点的云厂商类型。
    CloudType *string `json:"cloudType,omitempty"`

    // CloudAccountId 云连接点的云账号 ID。
    CloudAccountId *string `json:"cloudAccountId,omitempty"`

    // DcId 连接点所在的数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // CloudRegionId 云连接点的云地域 ID。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // HaType 云连接点的高可用类型。
    HaType *string `json:"haType,omitempty"`

    // VlanId 连接点的 VLAN ID。
    // 取值范围 2-4000。
    VlanId *int `json:"vlanId,omitempty"`

    // BandwidthMbps 连接点的骨干带宽限速。
    // 单位 Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // CloudBandwidthMbps 云连接点的云侧带宽限速。
    // 单位 Mbps。
    CloudBandwidthMbps *int `json:"cloudBandwidthMbps,omitempty"`

    // IpAddress 连接点的互联 IP 地址及掩码。
    IpAddress *string `json:"ipAddress,omitempty"`

    // BgpConnection 连接点的 BGP 连接配置。
    // 与静态路由二选一。
    BgpConnection *BGPConnection `json:"bgpConnection,omitempty"`

    // StaticRoutes 连接点的静态路由配置。
    // 与 BGP 连接二选一。
    StaticRoutes []*IPRoute `json:"staticRoutes,omitempty"`

    // IpSecTunnel IPSec 隧道类型。
    // 取值 FQDN 或 RemoteIP。
    IpSecTunnel *string `json:"ipSecTunnel,omitempty"`

    // CustomerPublicIP IPSec 客户侧公网 IP 地址。
    CustomerPublicIP *string `json:"customerPublicIP,omitempty"`

    // CustomerPrivateIP IPSec 客户侧私网 IP 地址。
    CustomerPrivateIP *string `json:"customerPrivateIP,omitempty"`

    // VirtualEdgePrivateIP IPSec Virtual Edge 侧私网 IP 地址。
    VirtualEdgePrivateIP *string `json:"virtualEdgePrivateIP,omitempty"`

    // Psk IPSec 预共享密钥（PSK）。
    Psk *string `json:"psk,omitempty"`

    // EnableHealthCheck 是否开启健康检查。
    // 默认不开启。
    EnableHealthCheck *bool `json:"enableHealthCheck,omitempty"`

    // BackupIpSec IPSec 备份隧道配置。
    BackupIpSec *BackupIPSecConfig `json:"backupIpSec,omitempty"`

    // IpSecBgpConnection IPSec 的 BGP 连接配置。
    // 与 IPSec 静态路由二选一。
    IpSecBgpConnection *IPSecBGPConnection `json:"ipSecBgpConnection,omitempty"`

    // IpSecStaticRoutes IPSec 的静态路由配置。
    // 与 IPSec BGP 连接二选一。
    IpSecStaticRoutes []*IPSecStaticRoute `json:"ipSecStaticRoutes,omitempty"`

    // MarketingInfo 市场活动相关信息，含是否使用 POC 代金券。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

}

// BGPConnection BGP 连接的配置信息。
type BGPConnection struct {

    // PeerIpAddress 对端互联 IP 地址及掩码。
    PeerIpAddress *string `json:"peerIpAddress,omitempty"`

    // PeerAsn 对端 BGP ASN。
    PeerAsn *int64 `json:"peerAsn,omitempty"`

    // Password BGP 会话的 MD5 密码。
    // 长度不超过 32 字符。
    Password *string `json:"password,omitempty"`

    // LocalAsn 本端 BGP ASN。
    LocalAsn *int64 `json:"localAsn,omitempty"`

}

// IPRoute 静态路由的配置信息。
type IPRoute struct {

    // Prefix 静态路由的目的网段（CIDR）。
    Prefix *string `json:"prefix,omitempty"`

    // NextHop 静态路由的下一跳 IP 地址。
    NextHop *string `json:"nextHop,omitempty"`

}

// BackupIPSecConfig IPSec 备份隧道的配置信息。
type BackupIPSecConfig struct {

    // DcId 备份 IPSec 隧道所在数据中心的 ID。
    DcId *string `json:"dcId,omitempty"`

    // Password 备份 IPSec 隧道的认证密码。
    // 长度 8-64 个字符。
    Password *string `json:"password,omitempty"`

    // CustomerPrivateIP 备份 IPSec 隧道客户侧私网 IP 地址。
    CustomerPrivateIP *string `json:"customerPrivateIP,omitempty"`

    // VirtualEdgePrivateIP 备份 IPSec 隧道 Virtual Edge 侧私网 IP 地址。
    VirtualEdgePrivateIP *string `json:"virtualEdgePrivateIP,omitempty"`

    // Psk 备份 IPSec 隧道的预共享密钥（PSK）。
    Psk *string `json:"psk,omitempty"`

}

// IPSecBGPConnection IPSec 的 BGP 连接配置信息。
type IPSecBGPConnection struct {

    // CustomerAsn 客户侧 BGP ASN。
    CustomerAsn *int64 `json:"customerAsn,omitempty"`

    // VirtualEdgeAsn Virtual Edge 侧 BGP ASN。
    VirtualEdgeAsn *int64 `json:"virtualEdgeAsn,omitempty"`

    // Password BGP 会话的认证密码。
    // 长度 8-64 个字符。
    Password *string `json:"password,omitempty"`

}

// IPSecStaticRoute IPSec 的静态路由配置信息。
type IPSecStaticRoute struct {

    // Cidr 静态路由的目的网段。
    // CIDR 格式。
    Cidr *string `json:"cidr,omitempty"`

}

type CreateCloudRouterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateCloudRouterResponseParams `json:"response,omitempty"`

}

// CreateCloudRouterResponseParams 
type CreateCloudRouterResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

}

// DescribeCloudRoutersRequest 
type DescribeCloudRoutersRequest struct {
    *common.BaseRequest

    // CloudRouterIds 三层网络的 ID 列表。
    // 长度不超过 100 个。
    CloudRouterIds []string `json:"cloudRouterIds,omitempty"`

    // CloudRouterName 三层网络名称。
    // 支持模糊匹配。
    CloudRouterName *string `json:"cloudRouterName,omitempty"`

    // CloudRouterStatus 三层网络的状态。
    CloudRouterStatus *string `json:"cloudRouterStatus,omitempty"`

    // EdgePointId 边缘连接点的 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则返回所有可见资源组内的三层网络。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeCloudRoutersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudRoutersResponseParams `json:"response,omitempty"`

}

// DescribeCloudRoutersResponseParams 
type DescribeCloudRoutersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的三层网络总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 三层网络列表。
    DataSet []*CloudRouter `json:"dataSet,omitempty"`

}

// CloudRouter 三层网络的详细信息。
type CloudRouter struct {

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // CloudRouterName 三层网络的名称。
    CloudRouterName *string `json:"cloudRouterName,omitempty"`

    // CloudRouterDescription 三层网络的描述信息。
    CloudRouterDescription *string `json:"cloudRouterDescription,omitempty"`

    // CreateTime 三层网络的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime 三层网络的过期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // RecycledTime 三层网络的回收时间。
    RecycledTime *string `json:"recycledTime,omitempty"`

    // EdgePoints 三层网络的边缘连接点列表。
    EdgePoints []*CloudRouterEdgePoint `json:"edgePoints,omitempty"`

    // CloudRouterStatus 三层网络的业务状态。
    CloudRouterStatus *string `json:"cloudRouterStatus,omitempty"`

    // ConnectivityStatus 三层网络的连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // ResourceGroupId 三层网络所属的资源组 ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 三层网络所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Period 三层网络的购买时长（月）。
    Period *int `json:"period,omitempty"`

    // Source 三层网络的业务来源。
    Source *string `json:"source,omitempty"`

    // Tags 三层网络关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// CloudRouterEdgePoint 三层网络边缘连接点的详细信息。
type CloudRouterEdgePoint struct {

    // EdgePointId 连接点的 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

    // EdgePointName 连接点的名称。
    EdgePointName *string `json:"edgePointName,omitempty"`

    // ConnectivityStatus 连接点的连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // DataCenter 连接点所在的数据中心信息。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // EdgePointType 连接点的类型。
    EdgePointType *string `json:"edgePointType,omitempty"`

    // CloudType 云连接点的云厂商类型。
    CloudType *string `json:"cloudType,omitempty"`

    // CloudAccountId 云连接点的云账号 ID。
    CloudAccountId *string `json:"cloudAccountId,omitempty"`

    // CloudRegionId 云连接点的云地域 ID。
    CloudRegionId *string `json:"cloudRegionId,omitempty"`

    // VpcId VPC 连接点的 VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // ZbgId ZBG 连接点的 ZBG ID。
    ZbgId *string `json:"zbgId,omitempty"`

    // ZbgRegionId ZBG 连接点所属的region。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

    // PortId 数据中心端口连接点的端口 ID。
    PortId *string `json:"portId,omitempty"`

    // SharedChannelId 共享通道ID。
    // 公有云接入点对应的云侧连接标识，仅公有云类型接入点时有值。
    SharedChannelId *string `json:"sharedChannelId,omitempty"`

    // VlanId 连接点的 VLAN ID。
    // 取值范围 2-4000。
    VlanId *int `json:"vlanId,omitempty"`

    // BandwidthMbps 连接点的骨干带宽限速。
    // 单位 Mbps。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BgpConnection 连接点的 BGP 连接配置。
    BgpConnection *BGPConnection `json:"bgpConnection,omitempty"`

    // StaticRoutes 连接点的静态路由配置。
    StaticRoutes []*IPRoute `json:"staticRoutes,omitempty"`

    // CreateTime 连接点的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // IpAddress 连接点的互联 IP 地址。
    IpAddress *string `json:"ipAddress,omitempty"`

}

// AddCloudRouterEdgePointsRequest 
type AddCloudRouterEdgePointsRequest struct {
    *common.BaseRequest

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // EdgePoints 新增的边缘连接点信息。
    EdgePoints []*CreateCloudRouterEdgePoint `json:"edgePoints,omitempty"`

}

type AddCloudRouterEdgePointsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AddCloudRouterEdgePointsResponseParams `json:"response,omitempty"`

}

// AddCloudRouterEdgePointsResponseParams 
type AddCloudRouterEdgePointsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EdgePointIds 新增的连接点 ID 列表。
    // 顺序与请求中的连接点保持一致。
    EdgePointIds []string `json:"edgePointIds,omitempty"`

}

// ModifyCloudRoutersAttributeRequest 
type ModifyCloudRoutersAttributeRequest struct {
    *common.BaseRequest

    // CloudRouterIds 三层网络的 ID 列表。
    // 数量不超过 100。
    CloudRouterIds []string `json:"cloudRouterIds,omitempty"`

    // CloudRouterName 三层网络名称。
    // 长度不超过 255，名称和描述至少指定其一。
    CloudRouterName *string `json:"cloudRouterName,omitempty"`

    // CloudRouterDescription 三层网络描述信息。
    // 长度不超过 255，名称和描述至少指定其一。
    CloudRouterDescription *string `json:"cloudRouterDescription,omitempty"`

}

type ModifyCloudRoutersAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteCloudRouterEdgePointRequest 
type DeleteCloudRouterEdgePointRequest struct {
    *common.BaseRequest

    // CloudRouterId 连接点所在的三层网络 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // EdgePointId 要移除的连接点 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

}

type DeleteCloudRouterEdgePointResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyCloudRouterEdgePointBandwidthRequest 
type ModifyCloudRouterEdgePointBandwidthRequest struct {
    *common.BaseRequest

    // CloudRouterId 连接点关联的三层网络 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // EdgePointId 三层网络连接点的 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

    // BandwidthMbps 需要修改的带宽限速。
    // 单位 Mbps，取值范围 1-500。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

}

type ModifyCloudRouterEdgePointBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyCloudRouterEdgePointRequest 
type ModifyCloudRouterEdgePointRequest struct {
    *common.BaseRequest

    // CloudRouterId 连接点关联的三层网络 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // EdgePointId 三层网络连接点的 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

    // BandwidthMbps 需要修改的带宽限速。
    // 单位 Mbps，取值范围 1-500。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // IpAddress 连接点的互联 IP 地址。
    IpAddress *string `json:"ipAddress,omitempty"`

    // BgpConnection BGP 连接配置。
    // 与静态路由二选一。
    BgpConnection *BGPConnection `json:"bgpConnection,omitempty"`

    // StaticRoutes 静态路由配置。
    // 与 BGP 连接二选一。
    StaticRoutes []*IPRoute `json:"staticRoutes,omitempty"`

}

type ModifyCloudRouterEdgePointResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteCloudRouterRequest 
type DeleteCloudRouterRequest struct {
    *common.BaseRequest

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

}

type DeleteCloudRouterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DestroyCloudRouterRequest 
type DestroyCloudRouterRequest struct {
    *common.BaseRequest

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

}

type DestroyCloudRouterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeCloudRouterEdgePointTrafficRequest 
type DescribeCloudRouterEdgePointTrafficRequest struct {
    *common.BaseRequest

    // EdgePointId 三层网络连接点的 ID。
    EdgePointId *string `json:"edgePointId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 格式，UTC 时区。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 格式，UTC 时区，默认为当前时间。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒，可选值：20、40、60、120、300、900。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribeCloudRouterEdgePointTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudRouterEdgePointTrafficResponseParams `json:"response,omitempty"`

}

// DescribeCloudRouterEdgePointTrafficResponseParams 
type DescribeCloudRouterEdgePointTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 流量明细数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入方向 95 峰值流量。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向平均流量。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向最大流量。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向最小流量。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出方向 95 峰值流量。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向平均流量。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向最大流量。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向最小流量。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 流量单位。
    // 如 bps。
    Unit *string `json:"unit,omitempty"`

}

// DescribeCloudRouterDCToDCTrafficRequest 
type DescribeCloudRouterDCToDCTrafficRequest struct {
    *common.BaseRequest

    // CloudRouterId 三层网络的 ID。
    CloudRouterId *string `json:"cloudRouterId,omitempty"`

    // SourceDcId 源数据中心 ID。
    SourceDcId *string `json:"sourceDcId,omitempty"`

    // DestinationDcId 目的数据中心 ID。
    DestinationDcId *string `json:"destinationDcId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 格式，UTC 时区。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 格式，UTC 时区，默认为当前时间。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒，可选值：20、40、60、120、300、900。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribeCloudRouterDCToDCTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCloudRouterDCToDCTrafficResponseParams `json:"response,omitempty"`

}

// DescribeCloudRouterDCToDCTrafficResponseParams 
type DescribeCloudRouterDCToDCTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 流量明细数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入方向 95 峰值流量。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向平均流量。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向最大流量。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向最小流量。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出方向 95 峰值流量。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向平均流量。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向最大流量。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向最小流量。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 流量单位。
    // 如 bps。
    Unit *string `json:"unit,omitempty"`

}

// InquiryCreateInternetPriceRequest 
type InquiryCreateInternetPriceRequest struct {
    *common.BaseRequest

    // PeerPortId 对端数据中心端口 ID。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // InternetDcId 本端数据中心 ID。
    // 为空代表本地连接（Local Internet）。
    InternetDcId *string `json:"internetDcId,omitempty"`

    // InternetType 网络计费方式。
    InternetType *string `json:"internetType,omitempty"`

    // CommitBandwidth 保底带宽。
    // 单位Mbps。
    // 有且仅当internetType=ByInstanceBandwidth95时该字段必传。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // Bandwidth 带宽限速。
    // 单位Mbps。
    // 最小值不能低于5Mbps。
    // 默认值为5Mbps。
    // 95 计费下必须大于等于 `commitBandwidth`。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // RoutingType 路由模式。
    RoutingType *string `json:"routingType,omitempty"`

    // PublicIPv4BlockSize 公网 IPv4 地址段大小列表。
    // 与 `publicIpList` 互斥，优先级更低。
    PublicIPv4BlockSize []int `json:"publicIPv4BlockSize,omitempty"`

    // BgpRouteType BGP入站路由类型。
    BgpRouteType *string `json:"bgpRouteType,omitempty"`

    // BgpTier BGP 档位。
    // 不传默认 PREMIUM（优质档）。
    // `zbgRegionId` 非空（基于 Router 的 Internet）时不支持 STANDARD。
    BgpTier *string `json:"bgpTier,omitempty"`

    // IpType IP 类型（IPV4 / IPV6）。
    // 默认 IPV4。
    IpType *string `json:"ipType,omitempty"`

    // PublicIpList 公网 IP 分配列表。
    // 与 `publicIPv4BlockSize` 互斥，优先级更高。
    // 传此字段时 `publicIPv4BlockSize` 被忽略。
    PublicIpList []*InternetIpRequest `json:"publicIpList,omitempty"`

    // ZbgRegionId ZBG 接入节点 ID。
    // 非空时走基于 Router 的 Internet 询价流程。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

    // HaConfig HA 高可用配置。
    // 非空时询价包含 2 条 VLL 价格。
    HaConfig *InternetHaConfig `json:"haConfig,omitempty"`

    // PublicInterconnectNetmask 公网互联块掩码。
    // 非空时响应包含公网互联 IP 块价格。
    PublicInterconnectNetmask *int `json:"publicInterconnectNetmask,omitempty"`

}

// InternetIpRequest 公网 IP 分配请求。
type InternetIpRequest struct {

    // Netmask CIDR 掩码长度。
    // IPv4 有效范围 24–30，IPv6 有效范围 48–64。
    Netmask *int `json:"netmask,omitempty"`

    // IpType IP 类型（IPV4 / IPV6）。
    IpType *string `json:"ipType,omitempty"`

    // IpNetworkType IP 类型。
    // 默认 BGP_IP（从 IP 池分配）。
    // LOCAL_IP 表示原生 IP。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

    // Amount 购买数量。
    // 指定相同掩码长度的 IP 块数量，默认为 1。
    Amount *int `json:"amount,omitempty"`

}

// InternetHaConfig Internet HA配置信息。
type InternetHaConfig struct {

    // HaMode HA 运行模式。
    HaMode *string `json:"haMode,omitempty"`

    // SecondaryPortId 备链路接入数据中心端口 ID。
    // 与顶层 peerPortId 必须同城不同 DC。
    SecondaryPortId *string `json:"secondaryPortId,omitempty"`

    // SecondaryPortVlanId 备链路数据中心端口 VLAN ID。
    SecondaryPortVlanId *int `json:"secondaryPortVlanId,omitempty"`

}

type InquiryCreateInternetPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryCreateInternetPriceResponseParams `json:"response,omitempty"`

}

// InquiryCreateInternetPriceResponseParams 
type InquiryCreateInternetPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PrivateConnectPrice 二层网络专线价格。
    // 可能为空。
    PrivateConnectPrice *PriceItem `json:"privateConnectPrice,omitempty"`

    // InternetBandwidthPrice Internet带宽价格。
    InternetBandwidthPrice *PriceItem `json:"internetBandwidthPrice,omitempty"`

    // PublicIpPrices 公网 IP 价格列表。
    PublicIpPrices []*InternetIpPrice `json:"publicIpPrices,omitempty"`

    // PublicInterconnectIpPrice 公网互联 IP 价格。
    // 仅 publicInterconnectNetmask 非空时返回。
    PublicInterconnectIpPrice *InternetIpPrice `json:"publicInterconnectIpPrice,omitempty"`

}

// InternetIpPrice IP 价格信息。
type InternetIpPrice struct {

    // Price 价格详情。
    Price *PriceItem `json:"price,omitempty"`

    // Netmask 掩码长度。
    Netmask *int `json:"netmask,omitempty"`

    // Qty 数量。
    Qty *int `json:"qty,omitempty"`

    // IpNetworkType IP 网络类型。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

}

// DescribeInternetTrafficRequest 
type DescribeInternetTrafficRequest struct {
    *common.BaseRequest

    // InternetId Internet ID。
    InternetId *string `json:"internetId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 UTC 格式：YYYY-MM-DDThh:mm:ssZ，默认为当前时间。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒，可选值：20、40、60、120、300、900。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribeInternetTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInternetTrafficResponseParams `json:"response,omitempty"`

}

// DescribeInternetTrafficResponseParams 
type DescribeInternetTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 带宽数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入口带宽95值。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入口带宽平均值。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入口带宽最大值。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入口带宽最小值。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出口带宽95值。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出口带宽平均值。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出口带宽最大值。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出口带宽最小值。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 带宽值单位。例如：bps。
    Unit *string `json:"unit,omitempty"`

}

// ModifyInternetsAttributeRequest 
type ModifyInternetsAttributeRequest struct {
    *common.BaseRequest

    // InternetIds Internet ID 列表。
    // 最多支持 100 个。
    InternetIds []string `json:"internetIds,omitempty"`

    // InternetName Internet名称。
    // 长度不超过 128 个字符。
    InternetName *string `json:"internetName,omitempty"`

    // InternetDescription Internet描述。
    InternetDescription *string `json:"internetDescription,omitempty"`

}

type ModifyInternetsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteInternetRequest 
type DeleteInternetRequest struct {
    *common.BaseRequest

    // InternetId Internet ID。
    InternetId *string `json:"internetId,omitempty"`

}

type DeleteInternetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyInternetConfigRequest 
type ModifyInternetConfigRequest struct {
    *common.BaseRequest

    // InternetId Internet 实例 ID。
    InternetId *string `json:"internetId,omitempty"`

    // Type 变配操作类型。
    Type *string `json:"type,omitempty"`

    // Bandwidth 目标带宽（Mbps）。
    // type=BANDWIDTH 时必填。
    // 95 计费下必须大于等于生效后的 `commitBandwidth`。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // CommitBandwidth 保底带宽（Mbps）。
    // type=BANDWIDTH 时有效，不填则与 `bandwidth` 相同。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // Bfd BFD 配置。
    // type=BFD 时填写；传 null 表示关闭 BFD。
    // 高可用 Internet 不允许关闭 BFD。
    Bfd *BFDConfig `json:"bfd,omitempty"`

    // Bgp BGP 配置参数。
    // type=BGP_ROUTE_TYPE、BGP_ASN_AS_SET、BGP_PASSWORD 时必填，并填写对应子字段。
    Bgp *InternetBgpConfigParam `json:"bgp,omitempty"`

    // PublicIPv4BlockSize IPv4 CIDR 掩码长度（24–32）。
    // type=ADD_CIDR_BLOCK、EXPAND_CIDR_BLOCK、SHRINK_CIDR_BLOCK 时必填。
    PublicIPv4BlockSize *int `json:"publicIPv4BlockSize,omitempty"`

    // IpUuid 目标 IP 块 UUID。
    // type=DEL_CIDR_BLOCK、EXPAND_CIDR_BLOCK、SHRINK_CIDR_BLOCK 时必填。
    IpUuid *string `json:"ipUuid,omitempty"`

    // IpNetworkType IP 网络类型。
    // type=ADD_CIDR_BLOCK 时有效，默认 BGP_IP。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

    // MarketingInfo 市场活动相关信息，含是否使用 POC 代金券。
    // type=ADD_CIDR_BLOCK 时有效；系统不存在可用 POC 代金券时，本次追加 IP 的下单会失败。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

}

// BFDConfig BFD配置。
type BFDConfig struct {

    // BfdTxInterval 发送间隔。
    // 单位：ms。
    // 取值范围：100～6000。
    BfdTxInterval *int `json:"bfdTxInterval,omitempty"`

    // BfdRxInterval 接收间隔。
    // 单位：ms。
    // 取值范围：100～6000。
    BfdRxInterval *int `json:"bfdRxInterval,omitempty"`

    // BfdMultiplier 本地检测倍数。
    // 取值范围：3～20。
    BfdMultiplier *int `json:"bfdMultiplier,omitempty"`

}

// InternetBgpConfigParam BGP 变配参数。
type InternetBgpConfigParam struct {

    // RouteType BGP inbound 路由类型。
    // type=BGP_ROUTE_TYPE 时必填。
    RouteType *string `json:"routeType,omitempty"`

    // AsnList ASN 列表。
    // type=BGP_ASN_AS_SET 时与 `asSetList` 二选一。
    // `asn` 创建后不支持修改。
    AsnList []int64 `json:"asnList,omitempty"`

    // AsSetList AS-SET 列表。
    // type=BGP_ASN_AS_SET 时与 `asnList` 二选一。
    // `asn` 创建后不支持修改。
    AsSetList []string `json:"asSetList,omitempty"`

    // Password BGP MD5 密码（长度 8–64）。
    // type=BGP_PASSWORD 时必填。
    Password *string `json:"password,omitempty"`

}

type ModifyInternetConfigResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DescribeInternetAvailableAsnsRequest struct {
    *common.BaseRequest

}

type DescribeInternetAvailableAsnsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInternetAvailableAsnsResponseParams `json:"response,omitempty"`

}

// DescribeInternetAvailableAsnsResponseParams 
type DescribeInternetAvailableAsnsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataSet 可用 ASN 列表。
    DataSet []*InternetAsnInfo `json:"dataSet,omitempty"`

}

// InternetAsnInfo 可用 ASN 信息。
type InternetAsnInfo struct {

    // Asn ASN 值。
    Asn *string `json:"asn,omitempty"`

    // AsnType ASN 类型。
    AsnType *string `json:"asnType,omitempty"`

}

// DescribeInternetDatacentersRequest 
type DescribeInternetDatacentersRequest struct {
    *common.BaseRequest

    // PeerPortId 对端数据中心端口 ID。
    // 传入时查询以该数据中心端口为接入侧的可连接数据中心列表。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // PeerDcId 对端数据中心 ID。
    PeerDcId *string `json:"peerDcId,omitempty"`

    // ZbgRegionId ZBG 接入节点 ID。
    // 非空时查询以该 ZBG 节点为接入侧的基于 Router 的 Internet 可连接 DC 列表。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

}

type DescribeInternetDatacentersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInternetDatacentersResponseParams `json:"response,omitempty"`

}

// DescribeInternetDatacentersResponseParams 
type DescribeInternetDatacentersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SupportSet 可连接数据中心结果集。
    SupportSet []*InternetDatacenter `json:"supportSet,omitempty"`

}

// InternetDatacenter 可连接数据中心信息。
type InternetDatacenter struct {

    // DataCenter 数据中心信息。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // AvailableRoutingTypes 该数据中心可用的路由模式列表。
    AvailableRoutingTypes []*InternetAvailableRoutingType `json:"availableRoutingTypes,omitempty"`

}

// InternetAvailableRoutingType Internet可用路由模式信息。
type InternetAvailableRoutingType struct {

    // RoutingType 路由模式。
    RoutingType *string `json:"routingType,omitempty"`

    // AvailableBgpRouteTypes 可选的 BGP 路由通告类型列表。
    // 仅 `routingType` 为 BGP 时有值。
    AvailableBgpRouteTypes []string `json:"availableBgpRouteTypes,omitempty"`

    // AvailableBgpTiers 可选的 BGP 档位列表。
    // 仅 `routingType` 为 BGP 时有值。
    AvailableBgpTiers []string `json:"availableBgpTiers,omitempty"`

    // PeerAsns 各 BGP 档位对应的 Zenlayer 侧（对端）AS 号，供客户本地路由器 BGP 邻居配置。
    // 仅 `routingType` 为 BGP 时有值。
    PeerAsns []*InternetPeerAsn `json:"peerAsns,omitempty"`

    // DeliveryType 开通方式。
    DeliveryType *string `json:"deliveryType,omitempty"`

    // PublicInterconnectNetmasks IPv4 公网互联可选掩码列表。
    // 目前仅 30 / 31。
    PublicInterconnectNetmasks []int `json:"publicInterconnectNetmasks,omitempty"`

}

// InternetPeerAsn BGP 档位与 Zenlayer 侧（对端）AS 号的对应关系。
type InternetPeerAsn struct {

    // Tier BGP 档位。
    Tier *string `json:"tier,omitempty"`

    // Asn 该档位对应的 Zenlayer 侧（对端）AS 号。
    Asn *int64 `json:"asn,omitempty"`

}

// DescribeInternetAvailableCidrBlocksRequest 
type DescribeInternetAvailableCidrBlocksRequest struct {
    *common.BaseRequest

    // InternetDcId 目标数据中心 ID。
    // 传入 `ipUuid` 时可不传，将从该 IP 块所在数据中心自动推导。
    InternetDcId *string `json:"internetDcId,omitempty"`

    // RoutingType 路由类型。
    // 不同路由类型下可用掩码范围不同；不传则返回全量掩码。
    RoutingType *string `json:"routingType,omitempty"`

    // ZbgRegionId ZBG 区域 ID。
    // ZBG 场景下必传。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

    // IpUuid IP 地址 UUID。
    // 传入后接口会自动推导所属数据中心和路由类型，仅返回掩码长度不小于当前 IP 块的可选项。
    IpUuid *string `json:"ipUuid,omitempty"`

}

type DescribeInternetAvailableCidrBlocksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInternetAvailableCidrBlocksResponseParams `json:"response,omitempty"`

}

// DescribeInternetAvailableCidrBlocksResponseParams 
type DescribeInternetAvailableCidrBlocksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Ipv4CidrBlocks 可用 IPv4 CIDR 块列表。
    Ipv4CidrBlocks []*InternetCidrBlock `json:"ipv4CidrBlocks,omitempty"`

    // Ipv6CidrBlocks 可用 IPv6 CIDR 块列表。
    Ipv6CidrBlocks []*InternetCidrBlock `json:"ipv6CidrBlocks,omitempty"`

}

// InternetCidrBlock 可用 CIDR 块信息。
type InternetCidrBlock struct {

    // Netmask 掩码长度。
    // IPv4 范围 24–32，IPv6 范围 48–64。
    Netmask *int `json:"netmask,omitempty"`

    // IpNetworkType IP 网络类型。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

}

// InquiryModifyInternetPriceRequest 
type InquiryModifyInternetPriceRequest struct {
    *common.BaseRequest

    // InternetId Internet 实例 ID。
    InternetId *string `json:"internetId,omitempty"`

    // Type 变配类型。
    // 支持 BANDWIDTH、ADD_CIDR_BLOCK、DEL_CIDR_BLOCK、EXPAND_CIDR_BLOCK、SHRINK_CIDR_BLOCK，BFD/BGP/HA 操作无费用，不允许传入。
    Type *string `json:"type,omitempty"`

    // Bandwidth 目标带宽（Mbps）。
    // type=BANDWIDTH 时必填。
    // 95 计费下必须大于等于 `commitBandwidth`。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // CommitBandwidth 保底带宽（Mbps）。
    // type=BANDWIDTH 时有效，不填则与 `bandwidth` 相同；95 计费（internetType=ByInstanceBandwidth95）下必填，不能用 `bandwidth` 代替。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // PublicIPv4BlockSize IPv4 CIDR 掩码长度（24–32）。
    // type=ADD_CIDR_BLOCK、EXPAND_CIDR_BLOCK、SHRINK_CIDR_BLOCK 时必填。
    PublicIPv4BlockSize *int `json:"publicIPv4BlockSize,omitempty"`

    // IpUuid 目标 IP 块 UUID。
    // type=DEL_CIDR_BLOCK、EXPAND_CIDR_BLOCK、SHRINK_CIDR_BLOCK 时必填。
    IpUuid *string `json:"ipUuid,omitempty"`

    // IpNetworkType IP 网络类型。
    // type=ADD_CIDR_BLOCK 时有效，默认 BGP_IP。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

    // MarketingInfo 市场活动相关信息，含是否使用 POC 代金券。
    // type=ADD_CIDR_BLOCK 时有效；询价口径需与实际下单一致。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

}

type InquiryModifyInternetPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryModifyInternetPriceResponseParams `json:"response,omitempty"`

}

// InquiryModifyInternetPriceResponseParams 
type InquiryModifyInternetPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PrivateConnectPrice 专线（VLL）价格。
    // BANDWIDTH 类型时可能有值，基于 Router 的 Internet 为空。
    PrivateConnectPrice *PriceItem `json:"privateConnectPrice,omitempty"`

    // PrivateConnectBandwidth 专线带宽（Mbps）。
    // BANDWIDTH 类型时有值。
    PrivateConnectBandwidth *int `json:"privateConnectBandwidth,omitempty"`

    // InternetPrice Internet 带宽价格。
    InternetPrice *PriceItem `json:"internetPrice,omitempty"`

    // InternetIpPrices 公网 CIDR 块价格列表。
    // ADD_CIDR_BLOCK、EXPAND_CIDR_BLOCK 类型时有值。
    InternetIpPrices []*InternetIpPriceItem `json:"internetIpPrices,omitempty"`

    // PublicInterconnectIpPrice 公网互联块价格。
    // 启用公网互联时填充，否则为空。
    PublicInterconnectIpPrice *InternetIpPriceItem `json:"publicInterconnectIpPrice,omitempty"`

}

// InternetIpPriceItem CIDR 块价格信息。
type InternetIpPriceItem struct {

    // Price 价格信息。
    Price *PriceItem `json:"price,omitempty"`

    // Netmask CIDR 掩码长度。
    Netmask *int `json:"netmask,omitempty"`

    // Amount 数量。
    Amount *int `json:"amount,omitempty"`

    // IpNetworkType IP 网络类型（BGP_IP / LOCAL_IP）。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

}

// CreateInternetRequest 
type CreateInternetRequest struct {
    *common.BaseRequest

    // InternetName Internet名称。
    // 长度不超过 128 个字符。
    InternetName *string `json:"internetName,omitempty"`

    // InternetDescription Internet描述。
    InternetDescription *string `json:"internetDescription,omitempty"`

    // PeerPortId 对端数据中心端口 ID。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // PeerPortVlan 对端数据中心端口 VLAN。
    PeerPortVlan *int `json:"peerPortVlan,omitempty"`

    // InternetDcId 本端数据中心 ID。
    // 为空代表本地连接（Local Internet）。
    // 传 `haConfig` 创建高可用 Internet 时必传。
    InternetDcId *string `json:"internetDcId,omitempty"`

    // InternetType 网络计费方式。
    InternetType *string `json:"internetType,omitempty"`

    // CommitBandwidth 保底带宽（Mbps）。
    // 95 计费（internetType=ByInstanceBandwidth95）下必传。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // Bandwidth 带宽（Mbps）。
    // 95 计费（internetType=ByInstanceBandwidth95）下必须大于等于 `commitBandwidth`。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // RoutingType 路由模式。
    RoutingType *string `json:"routingType,omitempty"`

    // PublicIPv4BlockSize 公网 IPv4 地址段大小列表。
    // 与 `publicIpList` 互斥，优先级更低。
    PublicIPv4BlockSize []int `json:"publicIPv4BlockSize,omitempty"`

    // Bfd BFD 配置。
    // 传 `haConfig` 创建高可用 Internet 时必传，且后续不允许关闭。
    Bfd *BFDConfig `json:"bfd,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Bgp BGP相关配置。
    Bgp *InternetBgpConfig `json:"bgp,omitempty"`

    // Tags 创建CIDR时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // PublicIpList 公网 IP 分配列表。
    // 与 `publicIPv4BlockSize` 互斥，优先级更高。
    // 传此字段时 `publicIPv4BlockSize` 被忽略。
    PublicIpList []*InternetIpRequest `json:"publicIpList,omitempty"`

    // ZbgRegionId ZBG 接入节点 ID。
    // 非空时走基于 Router 的 Internet 流程，与 `haConfig` 互斥。
    // 调用 **zec:DescribeInterconnectBorderGatewayRegions** 以获取可用的节点信息。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

    // HaConfig HA 高可用配置。
    // 非空时走 HA 创建流程，与 `zbgRegionId` 互斥，且此时 `internetDcId` 和 `bfd` 均必传。
    HaConfig *InternetHaConfig `json:"haConfig,omitempty"`

    // PublicInterconnectNetmask 公网互联块掩码。
    // 非空启用公网地址互联，仅 BGP / Static 路由支持。
    // 合法值见 **DescribeInternetDatacenters** 响应中 availableRoutingTypes[].publicInterconnectNetmasks。
    PublicInterconnectNetmask *int `json:"publicInterconnectNetmask,omitempty"`

}

// InternetBgpConfig BGP相关配置
type InternetBgpConfig struct {

    // RouteType 入站路由类型。
    RouteType *string `json:"routeType,omitempty"`

    // Tier BGP 档位。
    // STANDARD-普通 BGP，PREMIUM-优质 BGP。
    // 不传默认优质档（与拆分前行为一致）。
    Tier *string `json:"tier,omitempty"`

    // Asn 宣告出站路由的ASN号。
    Asn *int64 `json:"asn,omitempty"`

    // Password 加密认证秘钥。
    // 长度 8–64。
    Password *string `json:"password,omitempty"`

    // AsnList 宣告出站路由的ASN号列表。
    AsnList []int64 `json:"asnList,omitempty"`

    // AsSetList 宣告出站路由的AS-SET列表。
    AsSetList []string `json:"asSetList,omitempty"`

}

type CreateInternetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateInternetResponseParams `json:"response,omitempty"`

}

// CreateInternetResponseParams 
type CreateInternetResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 订单号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // InternetId Internet ID。
    InternetId *string `json:"internetId,omitempty"`

}

// DescribeInternetsRequest 
type DescribeInternetsRequest struct {
    *common.BaseRequest

    // InternetIds Internet ID 列表。
    // 最多支持 100 个 ID 查询。
    InternetIds []string `json:"internetIds,omitempty"`

    // InternetName Internet名称。
    // 模糊匹配。
    InternetName *string `json:"internetName,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则返回该用户可见的所有资源组内的Internet。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PeerPortId 对端数据中心端口 ID 过滤。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // InternetDcId 本端数据中心 ID 过滤。
    InternetDcId *string `json:"internetDcId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeInternetsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInternetsResponseParams `json:"response,omitempty"`

}

// DescribeInternetsResponseParams 
type DescribeInternetsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet Internet结果集。
    DataSet []*Internet `json:"dataSet,omitempty"`

}

// Internet Internet信息。
type Internet struct {

    // InternetId Internet ID。
    InternetId *string `json:"internetId,omitempty"`

    // InternetName Internet名称。
    InternetName *string `json:"internetName,omitempty"`

    // InternetDescription Internet描述。
    InternetDescription *string `json:"internetDescription,omitempty"`

    // DataCenter Internet所在数据中心。
    DataCenter *DatacenterInfo `json:"dataCenter,omitempty"`

    // PeerPortId 对端数据中心端口 ID。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // PeerPortName 对端数据中心端口名称。
    PeerPortName *string `json:"peerPortName,omitempty"`

    // PeerDataCenter 对端数据中心端口所在数据中心。
    PeerDataCenter *DatacenterInfo `json:"peerDataCenter,omitempty"`

    // DeliveryType 开通方式。
    DeliveryType *string `json:"deliveryType,omitempty"`

    // ResourceGroupId 资源组 ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // RoutingType 路由模式。
    RoutingType *string `json:"routingType,omitempty"`

    // InternetType 网络计费方式。
    InternetType *string `json:"internetType,omitempty"`

    // Bandwidth 带宽（Mbps）。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // CommitBandwidth 保底带宽（Mbps）。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

    // Bfd BFD 配置。
    Bfd *BFDConfig `json:"bfd,omitempty"`

    // Bgp BGP 相关配置。
    Bgp *InternetBgpConfig `json:"bgp,omitempty"`

    // Interconnect 互联地址配置。
    Interconnect *InternetInterconnect `json:"interconnect,omitempty"`

    // PrivateConnectId 关联的 VLL ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

    // PrivateConnectName 关联的 VLL 名称。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

    // PublicIpv4Addresses 公网 IPv4 地址列表。
    PublicIpv4Addresses []*IPAddress `json:"publicIpv4Addresses,omitempty"`

    // InternetStatus 业务状态。
    InternetStatus *string `json:"internetStatus,omitempty"`

    // ConnectivityStatus 链路连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // Tags 该 Internet 关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // PublicIpAddresses 公网 IP 地址列表。
    PublicIpAddresses []*InternetIpAddress `json:"publicIpAddresses,omitempty"`

    // HaMode 高可用模式。
    HaMode *string `json:"haMode,omitempty"`

    // ZbgRegionId ZBG 区域 ID。
    // ZBG 场景下的 Internet 将返回此字段。
    ZbgRegionId *string `json:"zbgRegionId,omitempty"`

    // PeerPortType 对端数据中心端口类型。
    PeerPortType *string `json:"peerPortType,omitempty"`

    // HaLinks HA 子链路列表。
    // 非 HA 模式下为 null；HA 模式下含两个子链路对象。
    HaLinks []*InternetHaLink `json:"haLinks,omitempty"`

}

// InternetInterconnect 互联地址配置。
type InternetInterconnect struct {

    // VendorIpv4Address Zenlayer 侧 IPv4 互联地址。
    VendorIpv4Address *string `json:"vendorIpv4Address,omitempty"`

    // CustomerIpv4Address 客户侧 IPv4 互联地址。
    CustomerIpv4Address *string `json:"customerIpv4Address,omitempty"`

    // VendorIpv6Address Zenlayer 侧 IPv6 互联地址。
    VendorIpv6Address *string `json:"vendorIpv6Address,omitempty"`

    // CustomerIpv6Address 客户侧 IPv6 互联地址。
    CustomerIpv6Address *string `json:"customerIpv6Address,omitempty"`

}

// IPAddress 描述IP信息。
type IPAddress struct {

    // IpAddress IP地址。
    IpAddress *string `json:"ipAddress,omitempty"`

    // Netmask 掩码。
    Netmask *int `json:"netmask,omitempty"`

    // GatewayIpAddress 网关IP地址。
    GatewayIpAddress *string `json:"gatewayIpAddress,omitempty"`

}

// InternetIpAddress Internet公网 IP 地址信息。
type InternetIpAddress struct {

    // IpUuid IP 块 UUID。
    // 变更（升降级/删除）时作为 ipUuid 传入。
    IpUuid *string `json:"ipUuid,omitempty"`

    // IpAddress IP 地址（CIDR 表示法，如 192.0.2.0/30）。
    IpAddress *string `json:"ipAddress,omitempty"`

    // Netmask 掩码长度。
    Netmask *int `json:"netmask,omitempty"`

    // GatewayIpAddress 网关 IP。
    GatewayIpAddress *string `json:"gatewayIpAddress,omitempty"`

    // IpType IP 类型（IPV4 / IPV6）。
    IpType *string `json:"ipType,omitempty"`

    // IpNetworkType IP 网络类型（BGP_IP / LOCAL_IP）。
    IpNetworkType *string `json:"ipNetworkType,omitempty"`

}

// InternetHaLink HA 子链路信息。
type InternetHaLink struct {

    // IsPrimary 当前是否为主线。
    // ACTIVE_STANDBY 模式下动态反映主备切换状态；ACTIVE_ACTIVE 模式下为 null。
    IsPrimary *bool `json:"isPrimary,omitempty"`

    // InternetStatus 子链路业务状态。
    InternetStatus *string `json:"internetStatus,omitempty"`

    // ConnectivityStatus 子链路连通性状态。
    ConnectivityStatus *string `json:"connectivityStatus,omitempty"`

    // PrivateConnectId 所属 VLL ID。
    PrivateConnectId *string `json:"privateConnectId,omitempty"`

    // PrivateConnectName 所属 VLL 名称。
    PrivateConnectName *string `json:"privateConnectName,omitempty"`

    // PeerPortId 对端数据中心端口 ID。
    PeerPortId *string `json:"peerPortId,omitempty"`

    // PeerPortName 对端数据中心端口名称。
    PeerPortName *string `json:"peerPortName,omitempty"`

    // PeerDataCenter 数据中心端口所在数据中心。
    PeerDataCenter *DatacenterInfo `json:"peerDataCenter,omitempty"`

    // PeerPortVlan VLAN ID。
    PeerPortVlan *int `json:"peerPortVlan,omitempty"`

    // Interconnect 互联 IP 配置。
    Interconnect *InternetInterconnect `json:"interconnect,omitempty"`

}

// AddLagMemberRequest 
type AddLagMemberRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // PortId 要加入 LAG 的数据中心端口 ID。
    // 端口须与 LAG 位于同一数据中心，端口规格和端口类别与 LAG 一致，处于 RUNNING 状态、未加入其他 LAG，且其上没有业务。
    // 可通过 **DescribeLagAvailablePorts** 接口（传入 `lagId`）获取。
    PortId *string `json:"portId,omitempty"`

}

type AddLagMemberResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RemoveLagMemberRequest 
type RemoveLagMemberRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // PortId 要移除的成员端口 ID。
    PortId *string `json:"portId,omitempty"`

}

type RemoveLagMemberResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteLagRequest 
type DeleteLagRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

}

type DeleteLagResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeLagTrafficRequest 
type DescribeLagTrafficRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // StartTime 查询开始时间。
    // ISO8601 标准 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // ISO8601 标准 UTC 格式：YYYY-MM-DDThh:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据采样周期。
    // 单位为秒。
    Period *int `json:"period,omitempty"`

    // Statistic 采样周期内流量数据的统计方式。
    Statistic *string `json:"statistic,omitempty"`

}

type DescribeLagTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLagTrafficResponseParams `json:"response,omitempty"`

}

// DescribeLagTrafficResponseParams 
type DescribeLagTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList LAG 聚合流量明细数据列表。
    DataList []*TrafficData `json:"dataList,omitempty"`

    // In95 入方向 95 峰值流量。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向平均流量。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向最大流量。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向最小流量。
    InMin *int64 `json:"inMin,omitempty"`

    // Out95 出方向 95 峰值流量。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向平均流量。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向最大流量。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向最小流量。
    OutMin *int64 `json:"outMin,omitempty"`

    // Unit 流量单位。
    // 如 bps。
    Unit *string `json:"unit,omitempty"`

    // MemberTrafficRatios 各成员端口在查询时间段内的流量占比。
    // 共享的 LAG 返回空列表。
    MemberTrafficRatios []*LagMemberTrafficRatio `json:"memberTrafficRatios,omitempty"`

}

// LagMemberTrafficRatio 描述 LAG 成员端口的流量占比。
type LagMemberTrafficRatio struct {

    // PortId 成员端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PortName 成员端口名称。
    PortName *string `json:"portName,omitempty"`

    // InPercentage 入方向流量占 LAG 总流量的百分比。
    // 按查询时间段内的平均流量计算，保留 1 位小数。
    InPercentage *float64 `json:"inPercentage,omitempty"`

    // OutPercentage 出方向流量占 LAG 总流量的百分比。
    // 按查询时间段内的平均流量计算，保留 1 位小数。
    OutPercentage *float64 `json:"outPercentage,omitempty"`

}

// DescribeLagsRequest 
type DescribeLagsRequest struct {
    *common.BaseRequest

    // PageSize 每页数量。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 页码。
    PageNum *int `json:"pageNum,omitempty"`

    // LagIds LAG ID 列表。
    LagIds []string `json:"lagIds,omitempty"`

    // LagName LAG 名称。
    // 支持模糊匹配、忽略大小写。
    LagName *string `json:"lagName,omitempty"`

    // DcId 数据中心 ID。
    // 可通过 **DescribeDataCenters** 接口获取。
    DcId *string `json:"dcId,omitempty"`

    // ResourceGroupId 资源组 ID。
    // 不传则返回该用户可见的所有资源组内的 LAG。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type DescribeLagsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLagsResponseParams `json:"response,omitempty"`

}

// DescribeLagsResponseParams 
type DescribeLagsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet LAG 列表结果集。
    DataSet []*LagDetail `json:"dataSet,omitempty"`

}

// LagDetail 描述 LAG 的详细信息。
type LagDetail struct {

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // LagName LAG 名称。
    LagName *string `json:"lagName,omitempty"`

    // DcId 数据中心 ID。
    DcId *string `json:"dcId,omitempty"`

    // DcName 数据中心名称。
    DcName *string `json:"dcName,omitempty"`

    // CityName 城市名称。
    CityName *string `json:"cityName,omitempty"`

    // AreaName 所在大区名称。
    AreaName *string `json:"areaName,omitempty"`

    // PortType 成员端口规格。
    // LAG 内所有成员端口规格一致。
    PortType *string `json:"portType,omitempty"`

    // PortCategory 数据中心端口类别。
    // LAG 内所有成员端口类别一致。
    PortCategory *string `json:"portCategory,omitempty"`

    // TotalBandwidth LAG 总带宽。
    // 单位 Mbps。
    // 带宽数据尚未同步时为空。
    TotalBandwidth *int `json:"totalBandwidth,omitempty"`

    // UsedBandwidth LAG 上业务已分配的带宽。
    // 单位 Mbps。
    // 带宽数据尚未同步时为空。
    UsedBandwidth *int `json:"usedBandwidth,omitempty"`

    // LagStatus LAG 业务状态。
    LagStatus *string `json:"lagStatus,omitempty"`

    // ConnectionStatus LAG 连接状态。
    ConnectionStatus *string `json:"connectionStatus,omitempty"`

    // MemberCount 成员端口数量。
    MemberCount *int `json:"memberCount,omitempty"`

    // MemberUpCount 物理状态为 Up 的成员端口数量。
    MemberUpCount *int `json:"memberUpCount,omitempty"`

    // BusinessCount LAG 上的业务数量。
    // 包括二层网络专线和三层网络。
    BusinessCount *int `json:"businessCount,omitempty"`

    // IsDeletable 是否允许删除 LAG。
    // 仅当 LAG 不是共享的、其上没有业务且只有 1 个成员端口时为 true。
    IsDeletable *bool `json:"isDeletable,omitempty"`

    // IsShared 是否为其他账号共享的 LAG。
    // 共享的 LAG 不能管理成员端口，也不能删除。
    IsShared *bool `json:"isShared,omitempty"`

    // Members 成员端口列表。
    // 共享的 LAG 返回空列表。
    Members []*LagMember `json:"members,omitempty"`

    // CreatedTime 创建时间。
    CreatedTime *string `json:"createdTime,omitempty"`

}

// LagMember 描述 LAG 成员端口的信息。
type LagMember struct {

    // PortId 成员端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PortName 成员端口名称。
    PortName *string `json:"portName,omitempty"`

    // PhysicalStatus 成员端口物理状态。
    PhysicalStatus *string `json:"physicalStatus,omitempty"`

    // MemberStatus 成员端口在 LAG 中的操作状态。
    MemberStatus *string `json:"memberStatus,omitempty"`

    // LacpStatus 成员端口的 LACP 协商状态。
    LacpStatus *string `json:"lacpStatus,omitempty"`

    // JoinTime 加入 LAG 的时间。
    JoinTime *string `json:"joinTime,omitempty"`

}

// CreateLagRequest 
type CreateLagRequest struct {
    *common.BaseRequest

    // PortId 作为 LAG 首个成员的数据中心端口 ID。
    // 端口须处于 RUNNING 状态、未加入其他 LAG，且其上没有业务。
    // 可通过 **DescribeLagAvailablePorts** 接口（不传 `lagId`）获取。
    PortId *string `json:"portId,omitempty"`

    // LagName LAG 名称。
    LagName *string `json:"lagName,omitempty"`

}

type CreateLagResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateLagResponseParams `json:"response,omitempty"`

}

// CreateLagResponseParams 
type CreateLagResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

}

// ModifyLagAttributeRequest 
type ModifyLagAttributeRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    LagId *string `json:"lagId,omitempty"`

    // LagName LAG 名称。
    LagName *string `json:"lagName,omitempty"`

}

type ModifyLagAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeLagAvailablePortsRequest 
type DescribeLagAvailablePortsRequest struct {
    *common.BaseRequest

    // LagId LAG ID。
    // 传入时返回可加入该 LAG 的数据中心端口；不传时返回可用于创建 LAG 的数据中心端口。
    LagId *string `json:"lagId,omitempty"`

}

type DescribeLagAvailablePortsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLagAvailablePortsResponseParams `json:"response,omitempty"`

}

// DescribeLagAvailablePortsResponseParams 
type DescribeLagAvailablePortsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataSet 可用的数据中心端口列表。
    DataSet []*LagAvailablePort `json:"dataSet,omitempty"`

}

// LagAvailablePort 描述可加入 LAG 的数据中心端口。
type LagAvailablePort struct {

    // PortId 数据中心端口 ID。
    PortId *string `json:"portId,omitempty"`

    // PortName 数据中心端口名称。
    PortName *string `json:"portName,omitempty"`

    // PortType 数据中心端口规格。
    PortType *string `json:"portType,omitempty"`

    // PhysicalStatus 数据中心端口物理状态。
    PhysicalStatus *string `json:"physicalStatus,omitempty"`

    // CityName 城市名称。
    CityName *string `json:"cityName,omitempty"`

}

