package zks

import "github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"


// DescribeKubernetesServiceStatusRequest 
type DescribeKubernetesServiceStatusRequest struct {
    *common.BaseRequest

}

type DescribeKubernetesServiceStatusResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeKubernetesServiceStatusResponseParams `json:"response,omitempty"`

}

type DescribeKubernetesServiceStatusResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Enabled 当前团队是否已授权Kubernetes服务；未授权返回false，查询失败返回错误。
    Enabled *bool `json:"enabled,omitempty"`

}

// EnableKubernetesServiceRequest 
type EnableKubernetesServiceRequest struct {
    *common.BaseRequest

}

type EnableKubernetesServiceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeClusterRegionsRequest 
type DescribeClusterRegionsRequest struct {
    *common.BaseRequest

}

type DescribeClusterRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterRegionsResponseParams `json:"response,omitempty"`

}

type DescribeClusterRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Regions 支持创建集群的节点列表。
    Regions []*ClusterRegion `json:"regions,omitempty"`

}

// ClusterRegion 支持创建集群的节点。
type ClusterRegion struct {

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // RegionName 节点名称。
    RegionName *string `json:"regionName,omitempty"`

    // Location 节点所在城市。
    Location *string `json:"location,omitempty"`

    // CityCode 节点所在城市的编码。
    CityCode *string `json:"cityCode,omitempty"`

    // CountryCode 节点所在国家或地区的编码，遵循ISO 3166-1 alpha-2。
    CountryCode *string `json:"countryCode,omitempty"`

    // Timezone 节点所在地的时区。
    Timezone *string `json:"timezone,omitempty"`

    // AreaName 节点所属大区的标识。
    AreaName *string `json:"areaName,omitempty"`

    // AreaTitle 节点所属大区的展示名。
    AreaTitle *string `json:"areaTitle,omitempty"`

    // AdministrativeRegion 节点所属的行政区划。
    AdministrativeRegion *string `json:"administrativeRegion,omitempty"`

}

// DescribeClusterSpecsRequest 
type DescribeClusterSpecsRequest struct {
    *common.BaseRequest

    // RegionId 节点ID，返回的管理费为该节点的价格。
    // 可通过调用 **DescribeClusterRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeClusterSpecsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterSpecsResponseParams `json:"response,omitempty"`

}

type DescribeClusterSpecsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Specs 可用于创建集群的规格，按展示顺序排列。
    Specs []*ClusterSpecInfo `json:"specs,omitempty"`

}

// ClusterSpecInfo 可用于创建集群的规格。
type ClusterSpecInfo struct {

    // ClusterSpec 规格代码，即 **CreateCluster** 的clusterSpec参数。
    ClusterSpec *string `json:"clusterSpec,omitempty"`

    // SpecName 规格的展示名，按请求语言返回。
    SpecName *string `json:"specName,omitempty"`

    // Description 规格的说明，按请求语言返回。
    Description *string `json:"description,omitempty"`

    // PodRate 标称的Pod调度速率，即每秒可调度的Pod数，单位：个/秒。
    // 为指定测试条件下的标称值，实际速率受集群规模与调度约束影响。
    // 未提供时为null。
    PodRate *int `json:"podRate,omitempty"`

    // ApiServerMaxInflightRequests API Server的并发请求数上限，为集群内全部API Server的合计值，单位：个。
    ApiServerMaxInflightRequests *int `json:"apiServerMaxInflightRequests,omitempty"`

    // EtcdStorageGiB etcd的存储大小，即集群可存放的Kubernetes对象数据容量，单位：GiB。
    EtcdStorageGiB *int `json:"etcdStorageGiB,omitempty"`

    // Price 该规格在指定节点的集群管理费（后付费，按您的折扣价），与 **InquiryPriceCreateCluster** 返回的clusterPrice一致。
    // 该节点未售卖此规格时为null。
    Price *PriceItem `json:"price,omitempty"`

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

// DescribeKubernetesVersionsRequest 
type DescribeKubernetesVersionsRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeClusterRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // QueryMode 查询范围。
    QueryMode *string `json:"queryMode,omitempty"`

    // KubernetesVersion 只查询该版本。
    KubernetesVersion *string `json:"kubernetesVersion,omitempty"`

    // QueryUpgradableVersion 是否返回可升级到的版本。
    // 与kubernetesVersion同时传入时，返回该版本可升级到的版本。
    QueryUpgradableVersion *bool `json:"queryUpgradableVersion,omitempty"`

}

type DescribeKubernetesVersionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeKubernetesVersionsResponseParams `json:"response,omitempty"`

}

type DescribeKubernetesVersionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Versions 符合条件的Kubernetes版本。
    Versions []*KubernetesVersion `json:"versions,omitempty"`

}

// KubernetesVersion Kubernetes 版本信息。
type KubernetesVersion struct {

    // Version 平台版本，如1.36.4-zenlayer.1。
    Version *string `json:"version,omitempty"`

    // Creatable 是否可新建集群。
    Creatable *bool `json:"creatable,omitempty"`

    // ReleaseTime 发布时间。
    ReleaseTime *string `json:"releaseTime,omitempty"`

    // ExpirationTime 停止维护时间。
    // 未公布时为null。
    ExpirationTime *string `json:"expirationTime,omitempty"`

    // UpgradableVersions 可升级到的版本。
    // 仅queryUpgradableVersion为true时返回。
    UpgradableVersions []string `json:"upgradableVersions,omitempty"`

    // Runtimes 该版本的Worker节点支持的容器运行时。
    // 未登记时为空数组。
    Runtimes []*KubernetesVersionRuntime `json:"runtimes,omitempty"`

}

// KubernetesVersionRuntime Kubernetes 版本支持的容器运行时。
type KubernetesVersionRuntime struct {

    // Name 运行时名称。
    // 目前只有containerd。
    Name *string `json:"name,omitempty"`

    // Version 运行时版本。
    Version *string `json:"version,omitempty"`

    // DefaultVersion 是否为新建节点时使用的默认版本；节点池创建时不指定版本就用它。
    DefaultVersion *bool `json:"defaultVersion,omitempty"`

}

// InquiryPriceCreateClusterRequest 
type InquiryPriceCreateClusterRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeClusterRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // ClusterSpec 集群规格。
    // 与 **CreateCluster** 的同名参数一致，集群管理费按规格计价。
    // 可通过调用 **DescribeClusterSpecs** 获取。
    ClusterSpec *string `json:"clusterSpec,omitempty"`

    // EndpointPublicAccess 是否开通API Server公网访问。
    // 与 **CreateCluster** 的同名参数一致，开通时多一个公网负载均衡。
    EndpointPublicAccess *bool `json:"endpointPublicAccess,omitempty"`

    // NatGatewayEnabled 是否创建NAT网关作为集群公网出口。
    // 与 **CreateCluster** 的同名参数一致，不传时使用平台默认值。
    NatGatewayEnabled *bool `json:"natGatewayEnabled,omitempty"`

    // MarketingOptions 市场营销的相关选项。
    // 询价只使用其中的促销码（discountCode），按促销码计算集群管理费的优惠，结果见discountCodeStatus；依赖资源的询价不支持促销码，resourcePrices为未使用促销码的价格。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // InternetChargeType 新建弹性公网IP的网络计费方式，与 **CreateCluster** 的同名参数一致，作用于开启公网访问时API负载均衡的公网IP和开启NAT网关时的出口公网IP。
    // 不传时使用平台默认的计费方式。
    // 都不新建公网IP（不开公网访问也不开NAT网关）时不能传。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // NetworkLineType 新建弹性公网IP的线路类型，同internetChargeType作用于本次创建的全部公网IP，不传时使用平台默认的线路。
    // 可通过调用 **zec:DescribeEipNetworkLineTypes** 查询节点支持的线路，**zec:DescribeEipInternetChargeTypes** 查询线路支持的计费方式。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps 新建弹性公网IP的带宽上限，单位：Mbps。
    // internetChargeType为ByBandwidth时必填，作为计费带宽；其余计费方式下只限速、不影响价格，不传时按公网IP产品的默认值。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // internetChargeType为BandwidthCluster时必填，其余计费方式不能传。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // TrafficPackageSize 流量包大小，单位：TB。
    // internetChargeType为ByTrafficPackage时可传，值为0或0.1的倍数，超出流量包的部分按流量计费；作用于本次新建的每个公网IP（各购买一份）。
    // 仅按月结算的账号支持，按小时结算的账号不能传。
    // 其余计费方式不能传。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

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

type InquiryPriceCreateClusterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateClusterResponseParams `json:"response,omitempty"`

}

type InquiryPriceCreateClusterResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ClusterPrice 集群管理费的价格。
    ClusterPrice *PriceItem `json:"clusterPrice,omitempty"`

    // ResourcePrices 集群依赖资源的价格。
    // 这些资源创建在您的账号下，按各自产品的后付费规则计费；为未使用促销码的价格。
    ResourcePrices []*ClusterResourcePrice `json:"resourcePrices,omitempty"`

    // DiscountCodeStatus 传入的促销码是否生效。
    DiscountCodeStatus *string `json:"discountCodeStatus,omitempty"`

    // ClusterPriceDiscounts 集群管理费上生效的优惠，包括促销码带来的与账号已有的优惠；clusterPrice已按这些优惠计算。
    ClusterPriceDiscounts []*ClusterPriceDiscount `json:"clusterPriceDiscounts,omitempty"`

}

// ClusterResourcePrice 集群依赖资源的一项价格。
type ClusterResourcePrice struct {

    // ResourceType 资源类型。
    ResourceType *string `json:"resourceType,omitempty"`

    // ResourceRole 同类资源的用途；无需区分时为null。
    ResourceRole *string `json:"resourceRole,omitempty"`

    // PriceType 计费项。
    PriceType *string `json:"priceType,omitempty"`

    // TrafficType 流量方向，仅priceType为BANDWIDTH时有值：ALL（不区分方向）、LOCAL（境内）、INTERNATIONAL（境外）。
    TrafficType *string `json:"trafficType,omitempty"`

    // Price 价格。
    Price *PriceItem `json:"price,omitempty"`

}

// ClusterPriceDiscount 集群管理费上生效的优惠。
type ClusterPriceDiscount struct {

    // DiscountName 优惠名称。
    DiscountName *string `json:"discountName,omitempty"`

    // Strength 优惠力度，含义随优惠类型而定（如折扣比例）。
    Strength *float64 `json:"strength,omitempty"`

    // DeductionAmount 优惠抵扣的金额。
    // 不是金额抵扣类优惠时为null。
    DeductionAmount *float64 `json:"deductionAmount,omitempty"`

    // DiscountCodeStatus 这项优惠与促销码的关系。
    // VALID表示由本次传入的促销码带来；REQUEST_NO_CODE表示不依赖促销码（如账号已有的折扣）。
    DiscountCodeStatus *string `json:"discountCodeStatus,omitempty"`

    // PromotionSaleCycle 优惠的生效时长，与promotionSaleCycleUnit一起使用；不限时长时为null。
    PromotionSaleCycle *int `json:"promotionSaleCycle,omitempty"`

    // PromotionSaleCycleUnit 优惠生效时长的单位：DAY或MONTH；不限时长时为null。
    PromotionSaleCycleUnit *string `json:"promotionSaleCycleUnit,omitempty"`

}

// CreateClusterRequest 
type CreateClusterRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeClusterRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // ClusterName 集群名称。
    // 1~63个字符，可包含数字、中文、英文字母和短划线（-），不能以短划线开头。
    // 不要求唯一。
    ClusterName *string `json:"clusterName,omitempty"`

    // ClusterSpec 集群规格，决定控制面规模。
    // 可通过调用 **DescribeClusterSpecs** 获取。
    ClusterSpec *string `json:"clusterSpec,omitempty"`

    // KubernetesVersion Kubernetes版本。
    // 可通过调用 **DescribeKubernetesVersions** 获取可新建的版本。
    KubernetesVersion *string `json:"kubernetesVersion,omitempty"`

    // VpcId 使用已有VPC时指定的VPC ID，须属于当前账号，且调用者对其所在资源组有创建集群的权限。
    // 可通过调用 **zec:DescribeVpcs** 获取。
    // 不传时系统为集群新建VPC。
    // 指定时必须同时传入subnetId和podSubnetIds，系统不会在该VPC中新建子网，但会在其中新建API负载均衡（选择NAT网关且该VPC中没有NAT网关时还会新建NAT网关；未传入securityGroupId时还会新建集群安全组），集群删除时不释放该VPC与您指定的子网。
    // 创建后不可修改。
    VpcId *string `json:"vpcId,omitempty"`

    // SubnetId 集群子网ID，集群的API负载均衡等资源使用该子网的地址。
    // 须属于vpcId且位于regionId指定的节点，须有IPv4网段，掩码长度不超过27且至少有16个可用IPv4地址（同时作为Pod子网时按Pod子网的要求），网段不能与该节点的平台保留网段重叠。
    // 指定vpcId时必填，未指定vpcId时不能传入。
    // 可通过调用 **zec:DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // PodSubnetIds Pod子网ID列表，Pod直接使用这些子网的地址。
    // 1~5个，不能重复，可以包含subnetId。
    // 须属于vpcId且位于regionId指定的节点，须有IPv4网段，掩码长度不超过26且至少有32个可用IPv4地址，网段不能与该节点的平台保留网段重叠。
    // 指定vpcId时必填，未指定vpcId时不能传入。
    // 可通过调用 **zec:DescribeSubnets** 获取。
    PodSubnetIds []string `json:"podSubnetIds,omitempty"`

    // SecurityGroupId 集群资源所在的安全组ID，须属于当前账号，不要求与vpcId关联，系统新建VPC时也可传入。
    // 集群的控制面网卡、API负载均衡、新建的NAT网关使用该安全组，它也是容器网络插件Pod网卡安全组的默认值。
    // 可通过调用 **zec:DescribeSecurityGroups** 获取。
    // 不传时系统为集群新建安全组。
    // 集群删除时不释放您指定的安全组。
    // 系统不会修改该安全组的规则：开通API Server公网访问时，请放行入方向TCP 6443端口；出方向请允许访问公网，网络插件需要访问Zenlayer OpenAPI。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // ServiceCidr Service网段，须为网络地址（主机位全为0），掩码长度12～28，且位于10.0.0.0/8、172.16.0.0/12、192.168.0.0/16、100.64.0.0/10之一；不能与集群VPC的网段重叠（使用已有VPC时与该VPC的全部网段比较），也不能与该节点的平台保留网段重叠，创建后不可修改。
    // 不传时使用平台默认网段。
    ServiceCidr *string `json:"serviceCidr,omitempty"`

    // ContainerNetworkType 容器网络类型，创建后不可修改。
    ContainerNetworkType *string `json:"containerNetworkType,omitempty"`

    // ProxyMode kube-proxy代理模式。
    // 不传时使用平台默认模式。
    ProxyMode *string `json:"proxyMode,omitempty"`

    // EndpointPublicAccess 是否开通API Server公网访问。
    EndpointPublicAccess *bool `json:"endpointPublicAccess,omitempty"`

    // NatGatewayEnabled 是否使用NAT网关作为集群公网出口。
    // 新建的NAT网关（按使用量CU计费）与出口EIP在您的账号下按后付费计费。
    // 使用已有VPC且该VPC中已有NAT网关时不新建，使用该NAT网关，并用它已绑定的EIP为集群子网和Pod子网配置SNAT规则。
    // 不传时使用平台默认值。
    NatGatewayEnabled *bool `json:"natGatewayEnabled,omitempty"`

    // Addons 创建时安装的组件。
    // 网络插件由containerNetworkType决定并由平台安装，不能在此指定；kube-proxy由平台安装，可以在此列出，但不能指定版本与配置；可为coredns、metrics-server等必装组件指定版本与配置。
    Addons []*AddonConfig `json:"addons,omitempty"`

    // Timezone 集群时区，IANA时区名。
    // 不传时使用节点所在地的时区。
    Timezone *string `json:"timezone,omitempty"`

    // ResourceGroupId 资源组ID。
    // 不传时放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建时为集群绑定的标签。
    Tags *TagAssociation `json:"tags,omitempty"`

    // MarketingOptions 市场营销的相关选项（促销码、POC代金券）。
    // 作用于集群管理费，并在创建过程中传给在您账号下新建的API负载均衡（含其公网IP）与NAT出口公网IP的订单；NAT网关不支持。
    // 可先通过 **InquiryPriceCreateCluster** 传入同一促销码确认管理费是否享受优惠。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // InternetChargeType 新建弹性公网IP的网络计费方式，作用于本次创建的全部公网IP：开启公网访问时API负载均衡的公网IP，以及开启NAT网关时的出口公网IP。
    // 不传时使用平台默认的计费方式。
    // 都不新建公网IP（不开公网访问也不开NAT网关）时不能传。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // NetworkLineType 新建弹性公网IP的线路类型，同internetChargeType作用于本次创建的全部公网IP，不传时使用平台默认的线路。
    // 可通过调用 **zec:DescribeEipNetworkLineTypes** 查询节点支持的线路，**zec:DescribeEipInternetChargeTypes** 查询线路支持的计费方式。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps 新建弹性公网IP的带宽上限，单位：Mbps。
    // internetChargeType为ByBandwidth时必填，作为计费带宽；其余计费方式下只限速、不影响价格，不传时按公网IP产品的默认值。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // internetChargeType为BandwidthCluster时必填，其余计费方式不能传。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // TrafficPackageSize 流量包大小，单位：TB。
    // internetChargeType为ByTrafficPackage时可传，值为0或0.1的倍数，超出流量包的部分按流量计费；作用于本次新建的每个公网IP（各购买一份）。
    // 仅按月结算的账号支持，按小时结算的账号不能传。
    // 其余计费方式不能传。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // MaintenanceConfig 集群维护设置。
    // 不传时不设置维护窗口，由平台安排维护时间。
    // 创建后可通过 **ModifyClusterAttribute** 修改。
    MaintenanceConfig *MaintenanceConfig `json:"maintenanceConfig,omitempty"`

    // DryRun 是否只预检请求。
    // 为true时只校验参数并补齐默认值，不创建集群，返回的各ID为null。
    DryRun *bool `json:"dryRun,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

// AddonConfig 组件配置。
type AddonConfig struct {

    // AddonName 组件名称。
    AddonName *string `json:"addonName,omitempty"`

    // Version 组件版本。
    // 不传时使用该节点的推荐版本。
    Version *string `json:"version,omitempty"`

    // Config 组件配置，JSON字符串。
    // 取值由组件定义，平台不做解析。
    Config *string `json:"config,omitempty"`

    // Disabled 是否禁用默认安装的组件。
    // 为true时不安装该组件；集群必装组件（如coredns、metrics-server）不能禁用。
    Disabled *bool `json:"disabled,omitempty"`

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

// MaintenanceConfig 集群维护设置。
type MaintenanceConfig struct {

    // WeeklyDays 维护窗口所在的星期（UTC），可选多天，重复的星期按一天计。
    // 所选天数乘以durationHours为每周累计时长，至少12小时。
    WeeklyDays []string `json:"weeklyDays,omitempty"`

    // StartTime 维护窗口开始时间，HH:mm格式，UTC。
    StartTime *string `json:"startTime,omitempty"`

    // DurationHours 每次维护窗口的时长，单位：小时，取值范围4~24。
    DurationHours *int `json:"durationHours,omitempty"`

}

type CreateClusterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateClusterResponseParams `json:"response,omitempty"`

}

type CreateClusterResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ClusterId 集群ID。
    // dryRun为true时为null。
    ClusterId *string `json:"clusterId,omitempty"`

    // TaskId 创建任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    // dryRun为true时为null。
    TaskId *string `json:"taskId,omitempty"`

    // OrderNumber 订单编号（后付费）。
    // dryRun时为null。
    OrderNumber *string `json:"orderNumber,omitempty"`

}

// DescribeClustersRequest 
type DescribeClustersRequest struct {
    *common.BaseRequest

    // ClusterIds 根据集群ID列表过滤。
    ClusterIds []string `json:"clusterIds,omitempty"`

    // ClusterName 根据集群名称过滤。
    // 首尾都加*时按名称包含匹配，只在末尾加*时按前缀匹配，否则精确匹配。
    ClusterName *string `json:"clusterName,omitempty"`

    // RegionIds 根据节点ID过滤，满足任一即可。
    RegionIds []string `json:"regionIds,omitempty"`

    // VpcId 根据VPC ID过滤。
    VpcId *string `json:"vpcId,omitempty"`

    // ClusterSpecs 根据集群规格过滤，满足任一即可。
    ClusterSpecs []string `json:"clusterSpecs,omitempty"`

    // ClusterStatuses 根据集群状态过滤，满足任一即可。
    ClusterStatuses []string `json:"clusterStatuses,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClustersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClustersResponseParams `json:"response,omitempty"`

}

type DescribeClustersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 集群结果集，按创建时间倒序。
    DataSet []*ClusterInfo `json:"dataSet,omitempty"`

}

// ClusterInfo 集群信息。
type ClusterInfo struct {

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // ClusterName 集群名称。
    ClusterName *string `json:"clusterName,omitempty"`

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 系统为集群创建的VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // VpcCidr 系统为集群创建的VPC的网段。
    // 使用已有VPC创建的集群为null。
    VpcCidr *string `json:"vpcCidr,omitempty"`

    // SubnetId 系统为集群创建的子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // SubnetCidr 集群子网的网段。
    SubnetCidr *string `json:"subnetCidr,omitempty"`

    // PodSubnets Pod子网，容器网络为VPC_NATIVE时Pod地址从这些子网分配，包含修改CNI组件后的变更。
    // 只在 **DescribeClusterDetail** 中返回，**DescribeClusters** 中为null。
    PodSubnets []*ClusterPodSubnet `json:"podSubnets,omitempty"`

    // SecurityGroupId 系统为集群创建的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // NatGatewayEnabled 是否创建了NAT网关作为集群公网出口。
    NatGatewayEnabled *bool `json:"natGatewayEnabled,omitempty"`

    // ClusterSpec 集群规格。
    ClusterSpec *string `json:"clusterSpec,omitempty"`

    // SpecName 集群规格的展示名，按请求语言返回。
    // 取集群创建时所用规格的展示名，没有时为null。
    SpecName *string `json:"specName,omitempty"`

    // ClusterStatus 集群状态。
    // 集群在回收站中为RECYCLE，从回收站恢复后回到进回收站前的状态。
    ClusterStatus *string `json:"clusterStatus,omitempty"`

    // InitVersion 创建集群时的Kubernetes版本。
    InitVersion *string `json:"initVersion,omitempty"`

    // CurrentVersion 当前Kubernetes版本。
    CurrentVersion *string `json:"currentVersion,omitempty"`

    // ContainerNetworkType 容器网络类型。
    ContainerNetworkType *string `json:"containerNetworkType,omitempty"`

    // ServiceCidr Service网段。
    ServiceCidr *string `json:"serviceCidr,omitempty"`

    // ProxyMode kube-proxy代理模式。
    ProxyMode *string `json:"proxyMode,omitempty"`

    // EndpointPublicAccess 是否开通API Server公网访问。
    // 公网访问地址创建完成前，apiServerEndpoint.internetEndpoint为null。
    EndpointPublicAccess *bool `json:"endpointPublicAccess,omitempty"`

    // ApiServerEndpoint API Server访问地址。
    ApiServerEndpoint *ApiServerEndpoint `json:"apiServerEndpoint,omitempty"`

    // NodeCount Worker节点数，只计加入中与运行中的节点，不含加入失败和删除中的节点。
    NodeCount *int `json:"nodeCount,omitempty"`

    // Timezone 集群时区。
    Timezone *string `json:"timezone,omitempty"`

    // ResourceGroup 集群所属的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 集群绑定的标签。
    Tags *Tags `json:"tags,omitempty"`

    // RecycleInfo 集群的回收站信息。
    // 集群不在回收站时为null；状态为WAIT时只允许删除集群，其他修改操作返回OPERATION_FAILED_FOR_RECYCLE_RESOURCE。
    RecycleInfo *ClusterRecycleInfo `json:"recycleInfo,omitempty"`

    // MaintenancePolicy 集群的维护策略：设置了维护窗口时，平台例行维护只在窗口内进行；未设置时由平台安排维护时间。
    // 只在查询集群详情时返回。
    MaintenancePolicy *MaintenancePolicyInfo `json:"maintenancePolicy,omitempty"`

    // CreateTime 集群创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // UpdateTime 集群最近更新时间。
    UpdateTime *string `json:"updateTime,omitempty"`

}

// ClusterPodSubnet 集群的Pod子网。
type ClusterPodSubnet struct {

    // SubnetId 子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // SubnetCidr 子网网段。
    // 查询失败时为null。
    SubnetCidr *string `json:"subnetCidr,omitempty"`

}

// ApiServerEndpoint API Server访问地址。
type ApiServerEndpoint struct {

    // IntranetEndpoint 内网访问地址，格式为https://IP:端口。
    // API负载均衡尚未就绪时为null。
    IntranetEndpoint *string `json:"intranetEndpoint,omitempty"`

    // InternetEndpoint 公网访问地址，格式为https://IP:端口。
    // 未开通公网访问或尚未就绪时为null。
    InternetEndpoint *string `json:"internetEndpoint,omitempty"`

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

// ClusterRecycleInfo 集群的回收站信息。
type ClusterRecycleInfo struct {

    // Status 回收站状态。
    Status *string `json:"status,omitempty"`

    // RecycleTime 计划释放时间。
    // 状态为WAIT时，到达该时间后集群被释放。
    RecycleTime *string `json:"recycleTime,omitempty"`

    // Processing 进入、恢复或释放是否正在处理中。
    Processing *bool `json:"processing,omitempty"`

}

// MaintenancePolicyInfo 集群维护策略。未设置维护窗口时由平台安排维护时间，计划时间见nextPlannedMaintenanceTime。
type MaintenancePolicyInfo struct {

    // WeeklyDays 维护窗口所在的星期（UTC）。
    // 未设置维护窗口（由平台安排维护时间）时不返回。
    WeeklyDays []string `json:"weeklyDays,omitempty"`

    // StartTime 维护窗口开始时间，HH:mm格式，UTC。
    // 未设置维护窗口（由平台安排维护时间）时不返回。
    StartTime *string `json:"startTime,omitempty"`

    // DurationHours 每次维护窗口的时长，单位：小时。
    // 未设置维护窗口（由平台安排维护时间）时不返回。
    DurationHours *int `json:"durationHours,omitempty"`

    // NextWindowStartTime 下一次维护窗口的开始时间。
    // 未设置维护窗口（由平台安排维护时间）时不返回。
    NextWindowStartTime *string `json:"nextWindowStartTime,omitempty"`

    // NextPlannedMaintenanceTime 最近一次计划维护的开始时间；没有已排期的维护时不返回。
    NextPlannedMaintenanceTime *string `json:"nextPlannedMaintenanceTime,omitempty"`

}

// DescribeClusterDetailRequest 
type DescribeClusterDetailRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeClusterDetailResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterDetailResponseParams `json:"response,omitempty"`

}

type DescribeClusterDetailResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Cluster 集群信息。
    Cluster *ClusterInfo `json:"cluster,omitempty"`

}

// DescribeClusterResourcesRequest 
type DescribeClusterResourcesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeClusterResourcesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterResourcesResponseParams `json:"response,omitempty"`

}

type DescribeClusterResourcesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Resources 集群关联的资源，按登记顺序返回，含已释放的资源。
    Resources []*ClusterResource `json:"resources,omitempty"`

}

// ClusterResource 集群关联的资源。
type ClusterResource struct {

    // ResourceType 资源类型。
    ResourceType *string `json:"resourceType,omitempty"`

    // ResourceRole 同类资源的用途；无需区分时为null。
    ResourceRole *string `json:"resourceRole,omitempty"`

    // InstanceId 资源ID。
    // 资源还在创建中、尚未获取到ID时为null。
    InstanceId *string `json:"instanceId,omitempty"`

    // CreatorType 资源的创建者。
    CreatorType *string `json:"creatorType,omitempty"`

    // ResourceStatus 资源状态。
    ResourceStatus *string `json:"resourceStatus,omitempty"`

    // DeleteByDefault 删除集群时是否默认释放该资源。
    // 系统创建的资源为true，用户已有的资源为false（开启公网访问时选择的已有公网IP只解绑、不释放；复用的已有NAT网关只撤销为本集群配置的SNAT规则与子网关联）；正在被其他集群使用的资源（见sharedClusters）为false。
    DeleteByDefault *bool `json:"deleteByDefault,omitempty"`

    // Changeable 删除集群时能否选择保留该资源（**DeleteCluster** 的retainResources）。
    // 系统创建的资源为true，用户已有的资源为false。
    Changeable *bool `json:"changeable,omitempty"`

    // SharedClusters 同时在使用该资源的其他集群。
    // 同一VPC中后创建的集群使用了本集群新建的NAT网关时，该NAT网关、其出口公网IP及其所在的集群安全组在此列出这些集群；不为空时删除本集群不会释放该资源，资源保留在您的账号下并继续计费。
    // 其他资源为空列表。
    SharedClusters []*SharedCluster `json:"sharedClusters,omitempty"`

    // CreateTime 资源登记时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// SharedCluster 同时在使用某个关联资源的其他集群。
type SharedCluster struct {

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // ClusterName 集群名称。
    ClusterName *string `json:"clusterName,omitempty"`

}

// InquiryPriceModifyClusterEndpointRequest 
type InquiryPriceModifyClusterEndpointRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // InternetChargeType 新建公网IP的网络计费方式。
    // 与 **ModifyClusterEndpoint** 的同名参数一致，不传时使用平台默认的计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // NetworkLineType 新建公网IP的线路类型。
    // 与 **ModifyClusterEndpoint** 的同名参数一致，不传时使用平台默认的线路。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps 新建公网IP的带宽上限，单位：Mbps。
    // 与 **ModifyClusterEndpoint** 的同名参数一致，internetChargeType为ByBandwidth时必填。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // 与 **ModifyClusterEndpoint** 的同名参数一致，internetChargeType为BandwidthCluster时必填，其余计费方式不能传。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // TrafficPackageSize 与 **ModifyClusterEndpoint** 的同名参数一致。
    // 流量包大小，单位：TB。
    // internetChargeType为ByTrafficPackage时可传，值为0或0.1的倍数，超出流量包的部分按流量计费；作用于本次新建的每个公网IP（各购买一份）。
    // 仅按月结算的账号支持，按小时结算的账号不能传。
    // 其余计费方式不能传。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

}

type InquiryPriceModifyClusterEndpointResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyClusterEndpointResponseParams `json:"response,omitempty"`

}

type InquiryPriceModifyClusterEndpointResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ResourcePrices 新建公网IP的价格，包括公网IP的保有费用和带宽或流量费用。
    // 公网IP创建在您的账号下，按后付费规则计费。
    ResourcePrices []*ClusterResourcePrice `json:"resourcePrices,omitempty"`

}

// ModifyClusterEndpointRequest 
type ModifyClusterEndpointRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // EndpointPublicAccess 是否开启API Server公网访问。
    // true：把一个公网IP绑定到集群的API负载均衡，开通公网访问，公网IP可新建或选择已有；false：从API负载均衡解绑并释放该公网IP，关闭公网访问，API负载均衡保留。
    EndpointPublicAccess *bool `json:"endpointPublicAccess,omitempty"`

    // EipId 选择已有的公网IP作为API Server的公网地址，不传则新建。
    // 仅开启公网访问时可传，传了就不能再传internetChargeType、networkLineType、bandwidthMbps、bandwidthClusterId。
    // 须与集群在同一节点、处于未绑定状态、调用者对其所在资源组有修改集群访问入口的权限，且为单个IPv4本地IP（不支持EIP Block和远端IP）。
    // 可通过调用 **zec:DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // InternetChargeType 新建公网IP的网络计费方式。
    // 仅开启公网访问且不传eipId时可传，不传时使用平台默认的计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // NetworkLineType 新建公网IP的线路类型。
    // 仅开启公网访问且不传eipId时可传，不传时使用平台默认的线路。
    // 可通过调用 **zec:DescribeEipNetworkLineTypes** 查询节点支持的线路，**zec:DescribeEipInternetChargeTypes** 查询线路支持的计费方式。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps 新建公网IP的带宽上限，单位：Mbps。
    // 仅开启公网访问且不传eipId时可传。
    // internetChargeType为ByBandwidth时必填，作为计费带宽；其余计费方式下只限速、不影响价格，不传时按公网IP产品的默认值。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // internetChargeType为BandwidthCluster时必填，其余计费方式不能传。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // TrafficPackageSize 流量包大小，单位：TB。
    // internetChargeType为ByTrafficPackage时可传，值为0或0.1的倍数，超出流量包的部分按流量计费；作用于本次新建的每个公网IP（各购买一份）。
    // 仅按月结算的账号支持，按小时结算的账号不能传。
    // 其余计费方式不能传。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

}

type ModifyClusterEndpointResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ModifyClusterEndpointResponseParams `json:"response,omitempty"`

}

type ModifyClusterEndpointResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    // 同一方向的修改进行中时返回该任务。
    TaskId *string `json:"taskId,omitempty"`

    // ApiServerInterruption 本次修改期间API Server是否会短暂不可用。
    // 单控制面节点的集群更新证书时为true。
    ApiServerInterruption *bool `json:"apiServerInterruption,omitempty"`

}

// ModifyClusterAttributeRequest 
type ModifyClusterAttributeRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // ClusterName 集群名称。
    // 1~63个字符，可包含数字、中文、英文字母和短划线（-），不能以短划线开头。
    // 不传时不修改。
    ClusterName *string `json:"clusterName,omitempty"`

    // WeeklyDays 维护窗口所在的星期（UTC），可选多天，重复的星期按一天计。
    // 所选天数乘以durationHours为每周累计时长，至少12小时。
    // 与startTime、durationHours须同时传入，整体替换当前维护窗口；只传空列表（不传startTime、durationHours）表示清空维护窗口，改为由平台安排维护时间；三者都不传时不修改。
    WeeklyDays []string `json:"weeklyDays,omitempty"`

    // StartTime 维护窗口开始时间，HH:mm格式，UTC。
    // 清空维护窗口时不传。
    StartTime *string `json:"startTime,omitempty"`

    // DurationHours 每次维护窗口的时长，单位：小时，取值范围4~24。
    // 清空维护窗口时不传。
    DurationHours *int `json:"durationHours,omitempty"`

}

type ModifyClusterAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteClusterRequest 
type DeleteClusterRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // RetainResources 删除集群时要保留的资源ID列表。
    // 须为 **DescribeClusterResources** 返回中changeable为true、且未释放的资源。
    // 保留的资源不再归集群管理，留在账号中继续计费。
    RetainResources []string `json:"retainResources,omitempty"`

    // RetainLoadBalancers 是否保留集群中 LoadBalancer 类型 Service 创建的负载均衡及随其创建的公网 IP。
    // 默认 false：随集群删除。
    // 保留的负载均衡不再归集群管理，留在账号中继续计费。
    RetainLoadBalancers *bool `json:"retainLoadBalancers,omitempty"`

}

type DeleteClusterResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteClusterResponseParams `json:"response,omitempty"`

}

type DeleteClusterResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 删除任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    // 集群已在删除中时返回进行中的删除任务。
    TaskId *string `json:"taskId,omitempty"`

}

// DescribeWorkerImagesRequest 
type DescribeWorkerImagesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    // 返回与该集群当前版本对应的 Kubernetes 版本匹配的镜像。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeWorkerImagesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeWorkerImagesResponseParams `json:"response,omitempty"`

}

type DescribeWorkerImagesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Images 可用于创建节点池的镜像，修订号大（较新）的在前。
    Images []*WorkerImageInfo `json:"images,omitempty"`

    // Runtimes 集群当前版本支持的容器运行时及版本，创建节点池时用来选 containerd 版本；未登记时为空数组。
    Runtimes []*KubernetesVersionRuntime `json:"runtimes,omitempty"`

}

// WorkerImageInfo 节点镜像信息。
type WorkerImageInfo struct {

    // ImageId 镜像ID，创建节点池时作为 imageId 传入。
    ImageId *string `json:"imageId,omitempty"`

    // ImageName 镜像展示名称。
    ImageName *string `json:"imageName,omitempty"`

    // OsName 操作系统。
    OsName *string `json:"osName,omitempty"`

    // OsDistro 操作系统发行版，如Ubuntu。
    OsDistro *string `json:"osDistro,omitempty"`

    // OsVersion 操作系统版本。
    OsVersion *string `json:"osVersion,omitempty"`

    // KubernetesVersion 镜像对应的上游 Kubernetes 版本。
    KubernetesVersion *string `json:"kubernetesVersion,omitempty"`

    // MinSystemDiskSize 最小系统盘，单位GiB。
    // 创建节点池时系统盘不得小于它；0表示无要求。
    MinSystemDiskSize *int `json:"minSystemDiskSize,omitempty"`

    // Description 镜像说明。
    Description *string `json:"description,omitempty"`

    // CreateTime 镜像登记时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// CreateNodePoolRequest 
type CreateNodePoolRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    // 集群须处于 RUNNING 状态。
    ClusterId *string `json:"clusterId,omitempty"`

    // NodePoolName 节点池名称。
    // 1~56个字符，只能包含小写字母、数字和短划线（-），须以字母或数字开头和结尾；同一集群内不能重复。
    // 节点名由它加随机后缀生成，最长 63 个字符。
    NodePoolName *string `json:"nodePoolName,omitempty"`

    // ZoneIds 可用区ID，须属于集群所在节点。
    // 可通过调用 **zec:DescribeZones** 获取。
    // 当前只支持一个可用区。
    ZoneIds []string `json:"zoneIds,omitempty"`

    // InstanceTypes 实例规格，当前只支持一个规格。
    // 可通过调用 **zec:DescribeZoneInstanceConfigInfos** 获取。
    InstanceTypes []string `json:"instanceTypes,omitempty"`

    // ImageId 节点镜像ID。
    // imageSource 为 OFFICIAL 时，须是已发布且与集群当前 Kubernetes 版本匹配的系统镜像，可通过调用 **DescribeWorkerImages** 获取；为 CUSTOM 时，是自己在 ZEC 制作的自定义镜像ID，可通过调用 **zec:DescribeCustomImages** 获取，须可用、已复制到集群所在节点，且系统为 Ubuntu。
    ImageId *string `json:"imageId,omitempty"`

    // ImageSource 节点镜像来源。
    // 不传时为 OFFICIAL。
    // 创建后不能修改。
    ImageSource *string `json:"imageSource,omitempty"`

    // Runtime 容器运行时，当前只支持 containerd，不传时为 containerd。
    // 可通过调用 **DescribeWorkerImages** 的 runtimes 查询。
    Runtime *string `json:"runtime,omitempty"`

    // RuntimeVersion 运行时版本，须是 **DescribeWorkerImages** 返回的 runtimes 里该运行时的版本。
    // 不传时使用集群当前版本的默认版本。
    // 节点池创建后可通过 ModifyNodePoolAttribute 修改，只对之后新建的节点生效。
    RuntimeVersion *string `json:"runtimeVersion,omitempty"`

    // SubnetId 节点所在子网ID，须属于集群VPC。
    // 不传时使用集群创建时系统建的子网。
    SubnetId *string `json:"subnetId,omitempty"`

    // SecurityGroupId 安全组ID，只支持一个。
    // 不传时使用集群的安全组。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // PublicNetwork 节点的公网IP配置。
    // 不传或enabled为false时节点不分配公网IP，通过集群NAT网关访问公网。
    // 只支持新建公网IP，随节点创建、随节点释放；每个节点一个。
    PublicNetwork *NodePoolPublicNetwork `json:"publicNetwork,omitempty"`

    // SystemDisk 系统盘。
    // 不传时由 ZEC 取镜像要求的最小值；传了 diskSize 时不得小于所选镜像的 minSystemDiskSize。
    SystemDisk *DiskSpec `json:"systemDisk,omitempty"`

    // DataDisks 数据盘，可多块。
    // 运行时盘（runtimeDisk）至多一块；运行时盘与需挂载的业务盘按大小在节点上识别，大小必须唯一，裸盘（format=false）之间可以重复。
    DataDisks []*DiskSpec `json:"dataDisks,omitempty"`

    // KeyPairId 登录密钥对ID，须存在且属于当前账号。
    // 与 password 二选一。
    KeyPairId *string `json:"keyPairId,omitempty"`

    // Password 登录密码，规则同 ZEC 实例密码：8~16位，必须同时包含字母（a-z、A-Z）、数字（0-9）和特殊字符，特殊字符仅支持 `~!@$^*-_=+|;:,.?，不符合时返回 INVALID_NODE_POOL_CONFIG。
    // 与 keyPairId 二选一。
    // 密码加密保存，扩容节点时使用，不会在任何接口中返回。
    Password *string `json:"password,omitempty"`

    // DesiredSize 初始节点数，大于0时同时创建扩容任务。
    DesiredSize *int `json:"desiredSize,omitempty"`

    // KubernetesConfig 节点的 Kubernetes 配置：标签、污点、kubelet 与 containerd 配置和初始化脚本。
    KubernetesConfig *NodePoolK8sNodeConfig `json:"kubernetesConfig,omitempty"`

    // Tags 透传到节点实例的标签。
    Tags []*NodePoolTag `json:"tags,omitempty"`

    // MarketingOptions 市场营销的相关选项（促销码、POC代金券）。
    // 创建节点池时传给在您账号下新建的节点实例的订单。
    // 促销码无效时不报错，只是不享受优惠；usePocVoucher 为 true 而账号没有可用的 POC 代金券时，对应节点创建失败。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    // 登录密码不参与参数比对。
    ClientToken *string `json:"clientToken,omitempty"`

}

// NodePoolPublicNetwork 节点的公网IP配置。只支持为节点新建公网IP，不支持绑定已有公网IP；公网IP随节点创建、随节点释放。
type NodePoolPublicNetwork struct {

    // Enabled 是否为节点分配公网IP。
    // 传false时不能再传下面的任何字段。
    Enabled *bool `json:"enabled,omitempty"`

    // InternetChargeType 公网IP的网络计费方式。
    // 不传时使用平台默认的计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // NetworkLineType 公网IP的线路类型。
    // 不传时使用平台默认的线路。
    // 可通过调用 **zec:DescribeEipNetworkLineTypes** 查询节点支持的线路，**zec:DescribeEipInternetChargeTypes** 查询线路支持的计费方式。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // BandwidthMbps 公网IP的带宽上限，单位：Mbps。
    // internetChargeType为ByBandwidth时必填，作为计费带宽；其余计费方式下只限速、不影响价格，不传时按公网IP产品的默认值。
    BandwidthMbps *int `json:"bandwidthMbps,omitempty"`

    // BandwidthClusterId 共享带宽包ID。
    // internetChargeType为BandwidthCluster时必填，其余计费方式不能传。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // TrafficPackageSize 流量包大小，单位：TB。
    // internetChargeType为ByTrafficPackage时可传，值为0或0.1的倍数，超出流量包的部分按流量计费；作用于每个新建节点的公网IP（各购买一份）。
    // 仅按月结算的账号支持，按小时结算的账号不能传。
    // 其余计费方式不能传。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

}

// DiskSpec 磁盘规格。
type DiskSpec struct {

    // DiskSize 磁盘大小，单位GiB，不小于1。
    // 系统盘不传时由 ZEC 取镜像要求的最小值，建池时即按该默认值落到节点池（空池也返回），之后查询返回实际值；系统盘传了时不得小于所选镜像的最小系统盘（见 **DescribeWorkerImages** 的 minSystemDiskSize）；数据盘必填。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskCategory 磁盘类型，取值同 ZEC：Basic NVMe SSD、Standard NVMe SSD。
    // 不传时用 ZEC 默认的标准型，建池时即落到节点池。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // BurstingEnabled 是否开启突发性能，默认 ZEC 取 false。
    // 经济型盘（Basic NVMe SSD）开启突发要求 team 已开通云盘性能突发，否则受理时返回 INVALID_CLOUD_RESOURCE_PARAMETER；标准型不受限。
    BurstingEnabled *bool `json:"burstingEnabled,omitempty"`

    // DiskAmount 同规格数据盘的块数，不小于1，默认1。
    // 仅数据盘使用（系统盘传了会被拒绝）；大于1只允许用于不格式化的裸盘（format=false）。
    DiskAmount *int `json:"diskAmount,omitempty"`

    // RuntimeDisk 是否作为运行时盘，仅数据盘使用（系统盘传了会被拒绝），默认 false，同一节点池至多一块。
    // 运行时盘存放 /var/lib/containerd、/var/lib/kubelet、/var/log/pods；不能指定 mountPoint，format 不能为 false。
    RuntimeDisk *bool `json:"runtimeDisk,omitempty"`

    // MountPoint 业务盘挂载点，仅数据盘使用（系统盘传了会被拒绝），绝对路径，不能是系统目录或运行时目录，同一节点池内不重复。
    // 非运行时盘且 format 不为 false 时必填；format=false 或运行时盘时不能传。
    MountPoint *string `json:"mountPoint,omitempty"`

    // Format 是否格式化（ext4）并挂载，仅数据盘使用（系统盘传了会被拒绝），默认 true。
    // false 表示保留为裸盘（如 local PV、Ceph），不能传 mountPoint。
    Format *bool `json:"format,omitempty"`

}

// NodePoolK8sNodeConfig 节点的 Kubernetes 配置。
type NodePoolK8sNodeConfig struct {

    // Labels 节点标签，键不能重复。
    Labels []*NodeLabel `json:"labels,omitempty"`

    // Taints 节点污点。
    Taints []*NodeTaint `json:"taints,omitempty"`

    // KubeletConfig kubelet 结构化参数，只开放受支持的项；未配置的项取平台默认值。
    // 只对之后新建的节点生效。
    KubeletConfig *NodePoolKubeletConfig `json:"kubeletConfig,omitempty"`

    // ContainerdConfig containerd 配置。
    // 只对之后新建的节点生效。
    ContainerdConfig *NodePoolContainerdConfig `json:"containerdConfig,omitempty"`

    // InitScript 节点首次启动时、kubelet 启动前执行的初始化脚本，Base64 编码（标准字母表、不含换行），解码后须为 UTF-8 文本；失败则节点不会加入集群。
    // 解码后不超过 24 KiB（24576 字节），超过时返回参数错误。
    // 脚本与平台生成的节点初始化配置一起作为实例 User Data 下发，合计须小于 64 KiB。
    InitScript *string `json:"initScript,omitempty"`

}

// NodeLabel 节点标签。
type NodeLabel struct {

    // Key 标签键，格式为 [前缀/]名称，同一节点池内不能重复；kubernetes.io、k8s.io、zks.zenlayer.com 域（含子域）下的标签由系统保留，不可设置。
    Key *string `json:"key,omitempty"`

    // Value 标签值，不超过 63 个字符，只允许字母、数字和 - _ .，且以字母或数字开头和结尾，可为空。
    Value *string `json:"value,omitempty"`

}

// NodeTaint 节点污点。
type NodeTaint struct {

    // Key 污点键，格式为 [前缀/]名称：名称不超过 63 个字符，只允许字母、数字和 - _ .，且以字母或数字开头和结尾；前缀是不超过 253 个字符的 DNS 子域名。
    // 同一个键与效果的组合不能重复。
    Key *string `json:"key,omitempty"`

    // Value 污点值，不超过 63 个字符，只允许字母、数字和 - _ .，且以字母或数字开头和结尾，可为空。
    Value *string `json:"value,omitempty"`

    // Effect 污点效果：NoSchedule、PreferNoSchedule、NoExecute。
    Effect *string `json:"effect,omitempty"`

}

// NodePoolKubeletConfig 节点池 kubelet 自定义参数，只对之后新建的节点生效。
type NodePoolKubeletConfig struct {

    // CpuManagerPolicy CPU 管理策略：none、static。
    CpuManagerPolicy *string `json:"cpuManagerPolicy,omitempty"`

    // TopologyManagerPolicy 拓扑管理策略：none、restricted、best-effort、single-numa-node。
    TopologyManagerPolicy *string `json:"topologyManagerPolicy,omitempty"`

    // MaxPods 单节点最大 Pod 数，1-1000。
    // 修改它不会改变分配的 IP 数量，过大可能让非 hostNetwork 的 Pod 分不到 IP。
    MaxPods *int `json:"maxPods,omitempty"`

    // CpuCFSQuota 对设置了 CPU limits 的容器是否强制 CPU CFS 配额。
    CpuCFSQuota *bool `json:"cpuCFSQuota,omitempty"`

    // PodPidsLimit 单 Pod 最大 PID 数，正整数，-1 表示不限制。
    PodPidsLimit *int `json:"podPidsLimit,omitempty"`

    // KubeAPIQPS 访问 API Server 的每秒查询数，1-50。
    KubeAPIQPS *int `json:"kubeAPIQPS,omitempty"`

    // KubeAPIBurst 访问 API Server 的突发上限，1-100，不得小于 kubeAPIQPS。
    KubeAPIBurst *int `json:"kubeAPIBurst,omitempty"`

    // EventRecordQPS 每秒产生的事件数，1-50。
    EventRecordQPS *int `json:"eventRecordQPS,omitempty"`

    // EventBurst 事件突发上限，1-100，不得小于 eventRecordQPS。
    EventBurst *int `json:"eventBurst,omitempty"`

    // RegistryPullQPS 镜像仓库每秒拉取数，1-50。
    RegistryPullQPS *int `json:"registryPullQPS,omitempty"`

    // RegistryBurst 镜像拉取突发上限，1-100，不得小于 registryPullQPS。
    RegistryBurst *int `json:"registryBurst,omitempty"`

    // SerializeImagePulls 是否串行拉取镜像。
    SerializeImagePulls *bool `json:"serializeImagePulls,omitempty"`

    // ContainerLogMaxSize 容器日志轮转的大小阈值，如 10Mi、100Mi。
    ContainerLogMaxSize *string `json:"containerLogMaxSize,omitempty"`

    // ContainerLogMaxFiles 容器日志文件最大个数，2-10。
    ContainerLogMaxFiles *int `json:"containerLogMaxFiles,omitempty"`

    // ContainerLogMaxWorkers 并发的容器日志轮转 worker 数，1-20。
    ContainerLogMaxWorkers *int `json:"containerLogMaxWorkers,omitempty"`

    // ContainerLogMonitorInterval 检查容器日志是否需要轮转的间隔，3s-60s。
    ContainerLogMonitorInterval *string `json:"containerLogMonitorInterval,omitempty"`

    // ImageGCHighThresholdPercent 磁盘使用率超过该百分比时持续做镜像 GC，60-95，须大于 imageGCLowThresholdPercent。
    ImageGCHighThresholdPercent *int `json:"imageGCHighThresholdPercent,omitempty"`

    // ImageGCLowThresholdPercent 磁盘使用率低于该百分比时不做镜像 GC，30-90。
    ImageGCLowThresholdPercent *int `json:"imageGCLowThresholdPercent,omitempty"`

    // ReadOnlyPort kubelet 只读端口，0 表示关闭，否则 1-65535。
    // 该端口无认证，不建议开启。
    ReadOnlyPort *int `json:"readOnlyPort,omitempty"`

    // ConfigMapAndSecretChangeDetectionStrategy ConfigMap、Secret 变更的探测方式：Get、Cache、Watch。
    ConfigMapAndSecretChangeDetectionStrategy *string `json:"configMapAndSecretChangeDetectionStrategy,omitempty"`

    // AllowedUnsafeSysctls 允许使用的不安全 sysctl，前缀只允许 kernel.shm、kernel.msg、kernel.sem、fs.mqueue.、net.，可带结尾的 *。
    AllowedUnsafeSysctls []string `json:"allowedUnsafeSysctls,omitempty"`

    // FeatureGates 特性门控，特性名不能重复。
    FeatureGates []*FeatureGate `json:"featureGates,omitempty"`

    // KubeReserved 为 Kubernetes 系统守护进程预留的资源。
    // 不配置时按节点规格取平台默认预留，只填部分字段时其余字段仍取默认。
    KubeReserved *ResourceReservation `json:"kubeReserved,omitempty"`

    // SystemReserved 为操作系统预留的资源。
    // 不配置时按节点规格取平台默认预留，只填部分字段时其余字段仍取默认。
    SystemReserved *ResourceReservation `json:"systemReserved,omitempty"`

    // EvictionHard 硬驱逐阈值，达到后立即驱逐 Pod。
    EvictionHard *EvictionSignals `json:"evictionHard,omitempty"`

    // EvictionSoft 软驱逐阈值，持续超过 evictionSoftGracePeriod 后驱逐 Pod；配置它时须同时配置对应信号的宽限期。
    EvictionSoft *EvictionSignals `json:"evictionSoft,omitempty"`

    // EvictionSoftGracePeriod 软驱逐的宽限期（时长，如 1m30s），信号须与 evictionSoft 一致。
    EvictionSoftGracePeriod *EvictionSignals `json:"evictionSoftGracePeriod,omitempty"`

}

// FeatureGate kubelet 特性门控。
type FeatureGate struct {

    // Name 特性名，只允许字母和数字，不能重复。
    Name *string `json:"name,omitempty"`

    // Enabled 是否开启。
    Enabled *bool `json:"enabled,omitempty"`

}

// ResourceReservation kubelet 资源预留。
type ResourceReservation struct {

    // Cpu CPU，如 100m、1。
    Cpu *string `json:"cpu,omitempty"`

    // Memory 内存，如 256Mi、1Gi。
    Memory *string `json:"memory,omitempty"`

    // EphemeralStorage 临时存储，如 1Gi。
    EphemeralStorage *string `json:"ephemeralStorage,omitempty"`

    // Pid PID 数量。
    Pid *string `json:"pid,omitempty"`

}

// EvictionSignals kubelet 驱逐信号。
type EvictionSignals struct {

    // MemoryAvailable memory.available。
    // 阈值为资源量（如 300Mi）或百分比（如 10%）；宽限期为时长（如 1m30s）。
    MemoryAvailable *string `json:"memoryAvailable,omitempty"`

    // NodefsAvailable nodefs.available。
    NodefsAvailable *string `json:"nodefsAvailable,omitempty"`

    // NodefsInodesFree nodefs.inodesFree。
    NodefsInodesFree *string `json:"nodefsInodesFree,omitempty"`

    // ImagefsAvailable imagefs.available。
    ImagefsAvailable *string `json:"imagefsAvailable,omitempty"`

    // ImagefsInodesFree imagefs.inodesFree。
    ImagefsInodesFree *string `json:"imagefsInodesFree,omitempty"`

    // PidAvailable pid.available。
    PidAvailable *string `json:"pidAvailable,omitempty"`

}

// NodePoolContainerdConfig 节点池 containerd 配置，只对之后新建的节点生效。
type NodePoolContainerdConfig struct {

    // RegistryMirrors 镜像加速：按镜像仓库配置一个或多个 mirror，按顺序尝试，最后回落到仓库本身。
    RegistryMirrors []*RegistryMirror `json:"registryMirrors,omitempty"`

    // InsecureRegistries 跳过 TLS 证书校验的镜像仓库，格式为 host 或 host:port。
    // 有安全风险，只建议用于自签名证书的测试仓库。
    InsecureRegistries []string `json:"insecureRegistries,omitempty"`

    // MaxConcurrentDownloads 镜像并发下载数，1-20。
    // 不传时使用 containerd 的默认值 3。
    MaxConcurrentDownloads *int `json:"maxConcurrentDownloads,omitempty"`

}

// RegistryMirror 某个镜像仓库的镜像加速配置。
type RegistryMirror struct {

    // Host 镜像仓库，格式为 host 或 host:port。
    Host *string `json:"host,omitempty"`

    // Mirrors 镜像加速地址列表。
    Mirrors []*Mirror `json:"mirrors,omitempty"`

}

// Mirror 镜像加速地址。
type Mirror struct {

    // Url 镜像加速地址，https://host[:port][/path]。
    // 路径各段不能为空、不能是 . 或 ..，不能带查询串、片段和结尾斜杠；不带路径时 containerd 自动补 /v2，路径以 /v2 结尾时也不再补。
    Url *string `json:"url,omitempty"`

    // OverridePath 是否使用 containerd 的 override_path，默认 false。
    // 为 true 时镜像地址里的路径原样当作 API 根，containerd 不再在路径后补 /v2（如 Harbor 代理项目 https://harbor.example.com/v2/proxy，请求 /v2/proxy/library/nginx/manifests/...）。
    // 地址带路径且不以 /v2 结尾时必须为 true，否则受理时返回 INVALID_NODE_POOL_CONFIG；路径以 /v2 结尾时开不开都行；不带路径时不能为 true，否则受理时返回 INVALID_NODE_POOL_CONFIG。
    OverridePath *bool `json:"overridePath,omitempty"`

}

// NodePoolTag 透传到 Worker 实例的标签。
type NodePoolTag struct {

    // Key 标签键，1~64个字符，同一节点池内不能重复；zks: 前缀由系统保留。
    Key *string `json:"key,omitempty"`

    // Value 标签值，1~64个字符。
    Value *string `json:"value,omitempty"`

}

type CreateNodePoolResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateNodePoolResponseParams `json:"response,omitempty"`

}

type CreateNodePoolResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NodePoolId 节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // TaskId 任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    // 初始节点数为0时没有任务，为null。
    TaskId *string `json:"taskId,omitempty"`

}

// ScaleNodePoolRequest 
type ScaleNodePoolRequest struct {
    *common.BaseRequest

    // NodePoolId 节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // Count 新增节点数（增量）。
    // 扩容后节点池的节点数不能超过单池上限（50），单次新增同样不超过 50。
    Count *int `json:"count,omitempty"`

    // MarketingOptions 市场营销的相关选项（促销码、POC代金券）。
    // 本次扩容新建的节点实例的订单使用，不沿用创建节点池时传的码。
    // 促销码无效时不报错，只是不享受优惠；usePocVoucher 为 true 而账号没有可用的 POC 代金券时，对应节点创建失败。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

type ScaleNodePoolResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ScaleNodePoolResponseParams `json:"response,omitempty"`

}

type ScaleNodePoolResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskId *string `json:"taskId,omitempty"`

}

// DescribeNodePoolsRequest 
type DescribeNodePoolsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // NodePoolIds 根据节点池ID列表过滤。
    NodePoolIds []string `json:"nodePoolIds,omitempty"`

    // NodePoolName 根据节点池名称精确过滤。
    NodePoolName *string `json:"nodePoolName,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeNodePoolsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNodePoolsResponseParams `json:"response,omitempty"`

}

type DescribeNodePoolsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 节点池结果集，按创建时间倒序。
    DataSet []*NodePoolInfo `json:"dataSet,omitempty"`

}

// NodePoolInfo 节点池信息。
type NodePoolInfo struct {

    // NodePoolId 节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // NodePoolName 节点池名称。
    NodePoolName *string `json:"nodePoolName,omitempty"`

    // ClusterId 所属集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // NodePoolStatus 节点池状态。
    // ACTIVE：可用；SCALING：扩容中；UPDATING：有节点正在移除；DELETING：删除中；FAILED：创建失败或删除未完成，可以删除，也可以增加、移除节点；移除失败节点的任务结束后回到 ACTIVE。
    NodePoolStatus *string `json:"nodePoolStatus,omitempty"`

    // ZoneIds 可用区ID。
    ZoneIds []string `json:"zoneIds,omitempty"`

    // InstanceTypes 实例规格。
    InstanceTypes []string `json:"instanceTypes,omitempty"`

    // ImageId 节点镜像ID；早期创建的节点池为null。
    ImageId *string `json:"imageId,omitempty"`

    // ImageSource 节点镜像来源。
    // 早期创建的节点池为OFFICIAL。
    ImageSource *string `json:"imageSource,omitempty"`

    // ImageName 节点镜像展示名称；镜像已下线时为null；自定义镜像（imageSource为CUSTOM）时是ZEC里的镜像名称，镜像已被删除或暂时无法获取时为null。
    ImageName *string `json:"imageName,omitempty"`

    // SubnetId 节点所在子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // SecurityGroupId 安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // PublicNetwork 节点公网IP配置；未给节点分配公网IP时为null。
    PublicNetwork *NodePoolPublicNetwork `json:"publicNetwork,omitempty"`

    // SystemDisk 系统盘。
    SystemDisk *DiskSpec `json:"systemDisk,omitempty"`

    // DataDisks 数据盘。
    DataDisks []*DiskSpec `json:"dataDisks,omitempty"`

    // LoginType 登录方式。
    LoginType *string `json:"loginType,omitempty"`

    // KeyPairId 登录密钥对ID，登录方式为 KEY_PAIR 时返回。
    // 密码不会返回。
    KeyPairId *string `json:"keyPairId,omitempty"`

    // KubernetesConfig 节点的 Kubernetes 配置。
    KubernetesConfig *NodePoolK8sNodeConfig `json:"kubernetesConfig,omitempty"`

    // Runtime 容器运行时，当前只有 containerd。
    Runtime *string `json:"runtime,omitempty"`

    // RuntimeVersion 节点池使用的运行时版本；没固定版本时返回集群当前版本里该运行时的默认版本（见 **DescribeWorkerImages** 的 runtimes），该版本没登记运行时清单时为null。
    RuntimeVersion *string `json:"runtimeVersion,omitempty"`

    // Tags 实例标签。
    Tags []*NodePoolTag `json:"tags,omitempty"`

    // DesiredSize 期望节点数。
    DesiredSize *int `json:"desiredSize,omitempty"`

    // TotalNodeCount 节点总数，含加入中、运行中、加入失败和删除中的节点，不含已释放的。
    TotalNodeCount *int `json:"totalNodeCount,omitempty"`

    // ReadyNodeCount 已加入集群的节点数（RUNNING）。
    ReadyNodeCount *int `json:"readyNodeCount,omitempty"`

    // FailedNodeCount 加入失败、尚未移除的节点数（FAILED）。
    // 大于 0 表示有节点没有建成，desiredSize 仍包含这些节点；在节点列表查看失败原因，移除失败节点后再扩容。
    FailedNodeCount *int `json:"failedNodeCount,omitempty"`

    // CreateTime 节点池创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// DescribeClusterNodesRequest 
type DescribeClusterNodesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // NodePoolId 根据节点池ID过滤。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // NodePoolIds 根据节点池ID列表过滤。
    // 与 nodePoolId 同时传入时取并集。
    NodePoolIds []string `json:"nodePoolIds,omitempty"`

    // Keyword 关键字，按节点名或实例ID模糊匹配。
    Keyword *string `json:"keyword,omitempty"`

    // InstanceIds 根据实例ID列表过滤。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // NodeNames 根据节点名列表精确过滤。
    NodeNames []string `json:"nodeNames,omitempty"`

    // NodeStatus 根据节点状态过滤。
    // 不传时不返回已释放的节点。
    NodeStatus *string `json:"nodeStatus,omitempty"`

    // K8sNodeStatus 根据节点在 Kubernetes 里的状态过滤，尚未获取到该状态的节点不会返回。
    // 节点就绪对应 nodeStatus=RUNNING 且 READY，未就绪对应 nodeStatus=RUNNING 且 NOT_READY。
    K8sNodeStatus *string `json:"k8sNodeStatus,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClusterNodesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterNodesResponseParams `json:"response,omitempty"`

}

type DescribeClusterNodesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 节点结果集，按创建时间倒序。
    DataSet []*NodeInfo `json:"dataSet,omitempty"`

}

// NodeInfo 节点信息。
type NodeInfo struct {

    // NodeId 节点ID，移除节点（**RemoveNodePoolNodes**）时使用；与 ZEC 实例ID不同，实例创建前就有。
    NodeId *string `json:"nodeId,omitempty"`

    // InstanceId 节点对应的 ZEC 实例ID；实例尚未创建时为null。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceType 实例规格；尚未选定时为null。
    InstanceType *string `json:"instanceType,omitempty"`

    // ZoneId 可用区ID；尚未选定时为null。
    ZoneId *string `json:"zoneId,omitempty"`

    // IpAddresses 实例的内网IP；实例尚未创建或查询失败时为null。
    IpAddresses []string `json:"ipAddresses,omitempty"`

    // NodePoolId 所属节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // NodePoolName 所属节点池名称。
    NodePoolName *string `json:"nodePoolName,omitempty"`

    // NodeName Kubernetes 中的节点名。
    NodeName *string `json:"nodeName,omitempty"`

    // NodeStatus 节点状态。
    // PROVISIONING：实例创建或加入集群中；RUNNING：已加入集群；FAILED：加入失败；DELETING：移出集群或释放实例中。
    NodeStatus *string `json:"nodeStatus,omitempty"`

    // InstanceName ZEC 实例名称；实例尚未创建或查询失败时为null。
    InstanceName *string `json:"instanceName,omitempty"`

    // InstanceStatus ZEC 实例状态原值；实例已被删除或释放时为 NOT_FOUND；实例尚未创建或查询失败时为null。
    InstanceStatus *string `json:"instanceStatus,omitempty"`

    // InstanceState 实例运行状态，由 instanceStatus 归一化；查询成功但实例已不存在时为 RELEASED。
    // 实例尚未创建、查询失败或处于不归类的中间状态时为null。
    // 节点是否在 Kubernetes 里就绪见 k8sNodeStatus。
    InstanceState *string `json:"instanceState,omitempty"`

    // K8sNodeStatus 节点在 Kubernetes 里的状态，状态变化后更新；尚未获取到时为null。
    // nodeStatus 为 RUNNING 且该字段为 NOT_READY 表示节点已加入集群但未就绪。
    K8sNodeStatus *string `json:"k8sNodeStatus,omitempty"`

    // K8sNodeReason k8sNodeStatus 为 NOT_READY 时 Kubernetes Ready 条件的 reason；集群里的 Node 对象已被删除时为 NodeNotFound。
    // 实例关机、在回收站或已释放见 instanceState，不写在这里。
    K8sNodeReason *string `json:"k8sNodeReason,omitempty"`

    // K8sNodeReportTime 最近一次获取到 k8sNodeStatus 的时间，可据此判断状态是否过期；集群不可达期间该时间不会更新。
    K8sNodeReportTime *string `json:"k8sNodeReportTime,omitempty"`

    // KubeletVersion kubelet 版本，实时查询集群得到，集群不可达时为null。
    KubeletVersion *string `json:"kubeletVersion,omitempty"`

    // PodCount 节点上未结束的 Pod 数，实时查询集群得到；实例已被删除（instanceStatus 为 NOT_FOUND）或节点失联（k8sNodeReason 为 NodeStatusUnknown）时为null，此时集群里残留的 Pod 没有在运行。
    PodCount *int `json:"podCount,omitempty"`

    // MaxPods 节点可运行的最大 Pod 数。
    MaxPods *int `json:"maxPods,omitempty"`

    // ErrorCode 失败时的错误码。
    ErrorCode *string `json:"errorCode,omitempty"`

    // ErrorMessage 失败原因与建议的处理方式，按请求语言返回。
    ErrorMessage *string `json:"errorMessage,omitempty"`

    // CreateTime 节点创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// ModifyNodePoolAttributeRequest 
type ModifyNodePoolAttributeRequest struct {
    *common.BaseRequest

    // NodePoolId 节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // NodePoolName 节点池名称。
    // 1~56个字符，只能包含小写字母、数字和短划线（-），须以字母或数字开头和结尾；同一集群内不能重复。
    // 节点名由它加随机后缀生成，最长 63 个字符。
    // 与其余可修改项至少传一个。
    NodePoolName *string `json:"nodePoolName,omitempty"`

    // SecurityGroupId 安全组ID。
    // 须存在且属于当前账号，可通过调用 **zec:DescribeSecurityGroups** 获取。
    // 只对修改之后新建的节点生效，存量节点不变；单值（ZEC 主网卡只能关联 1 个安全组）。
    // 与其余可修改项至少传一个。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // SubnetId 节点所在子网ID。
    // 须属于集群VPC（子网网段落在集群VPC的网段内），可通过调用 **zec:DescribeSubnets** 获取。
    // 只对修改之后新建的节点生效，存量节点不变；不能改成空，要回到集群子网请传集群子网ID。
    // 与其余可修改项至少传一个。
    SubnetId *string `json:"subnetId,omitempty"`

    // PublicNetwork 节点公网IP配置，整体替换：传了就覆盖原有配置（没填的项取平台默认值），enabled为false时之后的新节点不再分配公网IP，不传不修改。
    // 只对修改之后新建的节点生效，存量节点的公网IP和计费不变。
    // 与其余可修改项至少传一个。
    PublicNetwork *NodePoolPublicNetwork `json:"publicNetwork,omitempty"`

    // Runtime 容器运行时，当前只支持 containerd。
    // 只对修改之后新建的节点生效，存量节点不变。
    // 与其余可修改项至少传一个。
    Runtime *string `json:"runtime,omitempty"`

    // RuntimeVersion 运行时版本，须是 **DescribeWorkerImages** 返回的 runtimes 里该运行时的版本。
    // 只对修改之后新建的节点生效，存量节点不变。
    // 与其余可修改项至少传一个。
    RuntimeVersion *string `json:"runtimeVersion,omitempty"`

    // Labels 节点标签，整体替换：传了就覆盖原有标签，传空数组清空，不传不修改。
    // 规则同创建节点池的 kubernetesConfig.labels。
    // 只对修改之后新建的节点生效，存量节点不同步。
    // 与其余可修改项至少传一个。
    Labels []*NodeLabel `json:"labels,omitempty"`

    // Taints 节点污点，整体替换：传了就覆盖原有污点，传空数组清空，不传不修改。
    // 只对修改之后新建的节点生效，存量节点不同步。
    // 与其余可修改项至少传一个。
    Taints []*NodeTaint `json:"taints,omitempty"`

    // KubeletConfig kubelet 自定义参数，整体替换：传了就覆盖原有配置（没填的项取平台默认值），传空对象清空，不传不修改。
    // 只对修改之后新建的节点生效。
    // 与其余可修改项至少传一个。
    KubeletConfig *NodePoolKubeletConfig `json:"kubeletConfig,omitempty"`

    // ContainerdConfig containerd 配置，整体替换：传了就覆盖原有配置，传空对象清空，不传不修改。
    // 只对修改之后新建的节点生效。
    // 与其余可修改项至少传一个。
    ContainerdConfig *NodePoolContainerdConfig `json:"containerdConfig,omitempty"`

}

type ModifyNodePoolAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RemoveNodePoolNodesRequest 
type RemoveNodePoolNodesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // NodePoolId 节点池ID。
    // 不传时可跨节点池移除，传入时只允许移除该节点池内的节点。
    NodePoolId *string `json:"nodePoolId,omitempty"`

    // NodeIds 要移除的节点ID，即 **DescribeClusterNodes** 返回的 `nodeId`。
    // 仅 RUNNING、FAILED 状态的节点可移除，任一节点不满足时整体拒绝。
    NodeIds []string `json:"nodeIds,omitempty"`

    // DrainNode 移除前是否先排空节点（驱逐 Pod），默认 true。
    // 传 false 时跳过排空，直接移出并释放节点，不遵守 PodDisruptionBudget，节点上的 Pod 会被直接中断；适用于排空被 PDB 拦住（如节点池只剩一个节点）的场景。
    // 本次移除后集群里没有其他运行中的节点时，无论取值都不排空。
    DrainNode *bool `json:"drainNode,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

type RemoveNodePoolNodesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *RemoveNodePoolNodesResponseParams `json:"response,omitempty"`

}

type RemoveNodePoolNodesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskIds 任务ID列表，每个涉及的节点池一个任务，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskIds []string `json:"taskIds,omitempty"`

}

// DeleteNodePoolRequest 
type DeleteNodePoolRequest struct {
    *common.BaseRequest

    // NodePoolId 节点池ID。
    NodePoolId *string `json:"nodePoolId,omitempty"`

}

type DeleteNodePoolResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteNodePoolResponseParams `json:"response,omitempty"`

}

type DeleteNodePoolResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskId *string `json:"taskId,omitempty"`

}

// DescribeClusterUserKubeconfigRequest 
type DescribeClusterUserKubeconfigRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // PrivateIpAddress 访问方式。
    // true：通过内网访问集群；false：通过公网访问集群，集群须已开启 API Server 公网访问。
    PrivateIpAddress *bool `json:"privateIpAddress,omitempty"`

    // TemporaryDurationMinutes 临时凭据的有效期，单位：分钟。
    // 目前只支持 10080（7 天）。
    // 不传则获取长期凭据，证书有效期 3 年。
    TemporaryDurationMinutes *int `json:"temporaryDurationMinutes,omitempty"`

}

type DescribeClusterUserKubeconfigResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterUserKubeconfigResponseParams `json:"response,omitempty"`

}

type DescribeClusterUserKubeconfigResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Kubeconfig 完整的 kubeconfig 文本，内含客户端证书私钥，请妥善保管。
    Kubeconfig *string `json:"kubeconfig,omitempty"`

    // ExpireTime 凭据到期时间。
    ExpireTime *string `json:"expireTime,omitempty"`

}

// DescribeClusterCredentialsRequest 
type DescribeClusterCredentialsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // UserId 用户ID，只查询该用户的凭据。
    // 没有吊销凭据权限的调用者只能查询自己的凭据，传他人的用户ID时返回空列表。
    UserId *string `json:"userId,omitempty"`

    // Keyword 搜索关键字，按用户名或邮箱模糊匹配（也可填用户ID）。
    // 与 userId 同时给出时取交集。
    Keyword *string `json:"keyword,omitempty"`

    // Status 凭据状态，只查询该状态的凭据。
    Status *string `json:"status,omitempty"`

    // EndpointType 访问方式，只查询该访问方式的凭据。
    EndpointType *string `json:"endpointType,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClusterCredentialsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterCredentialsResponseParams `json:"response,omitempty"`

}

type DescribeClusterCredentialsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的凭据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 凭据结果集，按创建时间倒序。
    DataSet []*UserCredentialInfo `json:"dataSet,omitempty"`

}

// UserCredentialInfo 集群访问凭据。
type UserCredentialInfo struct {

    // CredentialId 凭据ID。
    CredentialId *string `json:"credentialId,omitempty"`

    // UserId 凭据所属用户ID。
    UserId *string `json:"userId,omitempty"`

    // UserName 凭据所属用户名。
    // 暂时无法获取时为空。
    UserName *string `json:"userName,omitempty"`

    // Email 凭据所属用户邮箱。
    // 暂时无法获取时为空。
    Email *string `json:"email,omitempty"`

    // Status 凭据状态。
    // ACTIVE：有效；EXPIRED：已过期；REVOKED：已吊销。
    Status *string `json:"status,omitempty"`

    // CredentialMode 凭据类型。
    // LONG：长期凭据；SHORT：7 天临时凭据。
    CredentialMode *string `json:"credentialMode,omitempty"`

    // EndpointType 访问方式。
    // INTERNAL：内网；PUBLIC：公网。
    EndpointType *string `json:"endpointType,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpireTime 到期时间。
    ExpireTime *string `json:"expireTime,omitempty"`

}

// RevokeClusterCredentialRequest 
type RevokeClusterCredentialRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // CredentialId 凭据ID，可通过调用 **DescribeClusterCredentials** 获取。
    CredentialId *string `json:"credentialId,omitempty"`

}

type RevokeClusterCredentialResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteClusterCredentialRequest 
type DeleteClusterCredentialRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // CredentialId 凭据ID，可通过调用 **DescribeClusterCredentials** 获取。
    CredentialId *string `json:"credentialId,omitempty"`

}

type DeleteClusterCredentialResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeAddonsRequest 
type DescribeAddonsRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeClusterRegions** 获取。
    // 未传clusterId时必填，须与kubernetesVersion同时传入；传入clusterId时忽略。
    RegionId *string `json:"regionId,omitempty"`

    // KubernetesVersion Kubernetes版本。
    // 可通过调用 **DescribeKubernetesVersions** 获取。
    // 未传clusterId时必填，须与regionId同时传入；传入clusterId时忽略。
    KubernetesVersion *string `json:"kubernetesVersion,omitempty"`

    // ClusterId 集群ID。
    // 传入时查询该集群可用的组件，regionId与kubernetesVersion被忽略。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeAddonsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAddonsResponseParams `json:"response,omitempty"`

}

type DescribeAddonsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Addons 可用的组件，每个组件为与Kubernetes版本兼容的最新版本。
    Addons []*AddonInfo `json:"addons,omitempty"`

}

// AddonInfo 可安装的组件。
type AddonInfo struct {

    // AddonName 组件名称。
    AddonName *string `json:"addonName,omitempty"`

    // DisplayName 组件展示名称。
    DisplayName *string `json:"displayName,omitempty"`

    // Category 组件类别。
    Category *string `json:"category,omitempty"`

    // Description 组件描述。
    Description *string `json:"description,omitempty"`

    // InstallByDefault 是否创建集群时默认安装。
    InstallByDefault *bool `json:"installByDefault,omitempty"`

    // Required 是否集群必装组件。
    // 为true时创建集群时自动安装且不能取消；installByDefault为true而required为false的组件可在创建集群时取消安装。
    Required *bool `json:"required,omitempty"`

    // Managed 是否托管组件。
    // 托管组件运行在平台托管的控制面上，集群中看不到它的Pod；创建集群时先于其他组件安装。
    Managed *bool `json:"managed,omitempty"`

    // Dependencies 依赖的组件名称。
    // 安装本组件前须已安装这些组件，或在同一次请求中一并安装。
    Dependencies []string `json:"dependencies,omitempty"`

    // Version 组件版本。
    // 为与查询条件中的Kubernetes版本兼容的最新版本，安装时不指定版本即使用该版本。
    Version *string `json:"version,omitempty"`

    // AppVersion 组件内上游程序的版本。
    AppVersion *string `json:"appVersion,omitempty"`

    // ConfigSchema 组件配置的JSON Schema（draft-07）。
    // 安装或修改时传入的config须符合该Schema；为null表示该组件不支持配置。
    ConfigSchema *string `json:"configSchema,omitempty"`

    // SupportedActions 组件支持的操作。
    // 取值：Install（安装）、Upgrade（升级）、Modify（修改配置）、Uninstall（卸载）。
    SupportedActions []string `json:"supportedActions,omitempty"`

    // Architecture 组件支持的CPU架构。
    Architecture []string `json:"architecture,omitempty"`

}

// DescribeAddonRequest 
type DescribeAddonRequest struct {
    *common.BaseRequest

    // AddonName 组件名称。
    // 可通过调用 **DescribeAddons** 获取。
    AddonName *string `json:"addonName,omitempty"`

    // Version 组件版本。
    // 不传时查询可用的最新版本。
    // 查询已安装组件可升级到的版本时，传入已安装的版本。
    Version *string `json:"version,omitempty"`

    // RegionId 节点ID。
    // 可通过调用 **DescribeClusterRegions** 获取。
    // 未传clusterId时必填，须与kubernetesVersion同时传入；传入clusterId时忽略。
    RegionId *string `json:"regionId,omitempty"`

    // KubernetesVersion Kubernetes版本。
    // 可通过调用 **DescribeKubernetesVersions** 获取。
    // 未传clusterId时必填，须与regionId同时传入；传入clusterId时忽略。
    KubernetesVersion *string `json:"kubernetesVersion,omitempty"`

    // ClusterId 集群ID。
    // 传入时按该集群查询，regionId与kubernetesVersion被忽略。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeAddonResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAddonResponseParams `json:"response,omitempty"`

}

type DescribeAddonResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Addon 组件信息。
    // version为查询的版本；未指定版本时为可用的最新版本。
    Addon *AddonInfo `json:"addon,omitempty"`

    // NewerVersions 可升级到的更新版本。
    // 查询的版本已是最新时为空。
    NewerVersions []*AddonNewerVersion `json:"newerVersions,omitempty"`

}

// AddonNewerVersion 组件可升级到的更新版本。
type AddonNewerVersion struct {

    // Version 组件版本。
    Version *string `json:"version,omitempty"`

    // Upgradable 是否可以从查询的版本升级到该版本。
    Upgradable *bool `json:"upgradable,omitempty"`

    // MinimumClusterVersion 该版本支持的最低Kubernetes版本。
    MinimumClusterVersion *string `json:"minimumClusterVersion,omitempty"`

}

// DescribeClusterAddonsRequest 
type DescribeClusterAddonsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeClusterAddonsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterAddonsResponseParams `json:"response,omitempty"`

}

type DescribeClusterAddonsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Addons 集群中已安装的组件，按组件名称排序。
    Addons []*ClusterAddonInfo `json:"addons,omitempty"`

}

// ClusterAddonInfo 集群中已安装的组件。
type ClusterAddonInfo struct {

    // AddonName 组件名称。
    AddonName *string `json:"addonName,omitempty"`

    // DisplayName 组件展示名。
    // 暂时无法获取时为null。
    DisplayName *string `json:"displayName,omitempty"`

    // Category 组件类别。
    // 暂时无法获取时为null。
    Category *string `json:"category,omitempty"`

    // ComponentType 组件类型。
    // 控制面组件（kube-apiserver、kube-controller-manager、kube-scheduler）随集群创建，只能查看，不能安装、修改配置、卸载或升级。
    ComponentType *string `json:"componentType,omitempty"`

    // Version 组件版本。
    Version *string `json:"version,omitempty"`

    // Managed 是否托管组件。
    // 托管组件运行在平台托管的控制面上，集群中看不到它的Pod。
    Managed *bool `json:"managed,omitempty"`

    // OperationState 操作状态，表示平台正在对组件做什么。
    OperationState *string `json:"operationState,omitempty"`

    // HealthPhase 健康状态。
    // operationState为ACTIVE时返回，其他状态下为null；暂时无法获取时为UNKNOWN。
    HealthPhase *string `json:"healthPhase,omitempty"`

    // Config 最近一次安装时指定的组件配置，JSON字符串。
    // 未指定时为null，表示全部使用默认值；最近一次安装失败时，可能与集群中实际生效的配置不同。
    Config *string `json:"config,omitempty"`

}

// InstallClusterAddonsRequest 
type InstallClusterAddonsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // Addons 要安装的组件。
    // 同一组件不能重复指定。
    Addons []*InstallAddonConfig `json:"addons,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

// InstallAddonConfig 要安装的组件。
type InstallAddonConfig struct {

    // AddonName 组件名称。
    // 可通过调用 **DescribeAddons** 获取。
    AddonName *string `json:"addonName,omitempty"`

    // Version 组件版本。
    // 不传时使用 **DescribeAddons** 返回的版本（与集群Kubernetes版本兼容的最新版本）。
    Version *string `json:"version,omitempty"`

    // Config 组件配置，JSON字符串。
    // 须符合该版本的configSchema。
    // 不传时全部使用默认值。
    Config *string `json:"config,omitempty"`

}

type InstallClusterAddonsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InstallClusterAddonsResponseParams `json:"response,omitempty"`

}

type InstallClusterAddonsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskIds 每个组件的安装任务ID，顺序与请求中的addons一致。
    // 可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskIds []string `json:"taskIds,omitempty"`

}

// ModifyClusterAddonRequest 
type ModifyClusterAddonRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // AddonName 组件名称。
    // 可通过调用 **DescribeClusterAddons** 获取。
    AddonName *string `json:"addonName,omitempty"`

    // Config 修改后的完整组件配置，JSON字符串，须符合该版本的configSchema。
    // 未出现的字段按默认值处理，不保留原值；传{}表示全部使用默认值。
    // configSchema中的必填字段（如网络插件的Pod子网与安全组）必须传入，可从 **DescribeClusterAddons** 返回的config中取当前值。
    Config *string `json:"config,omitempty"`

}

type ModifyClusterAddonResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ModifyClusterAddonResponseParams `json:"response,omitempty"`

}

type ModifyClusterAddonResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 修改任务ID，可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskId *string `json:"taskId,omitempty"`

}

// UpgradeClusterAddonsRequest 
type UpgradeClusterAddonsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // Addons 要升级的组件。
    // 同一组件不能重复指定。
    Addons []*UpgradeAddonConfig `json:"addons,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

// UpgradeAddonConfig 要升级的组件。
type UpgradeAddonConfig struct {

    // AddonName 组件名称。
    // 可通过调用 **DescribeClusterAddons** 获取。
    AddonName *string `json:"addonName,omitempty"`

    // NextVersion 目标版本。
    // 可通过调用 **DescribeAddon** 获取可升级到的版本；也可以指定比当前版本旧的版本。
    NextVersion *string `json:"nextVersion,omitempty"`

    // Config 组件配置，JSON字符串，须符合目标版本的configSchema。
    // 不传时沿用当前配置。
    Config *string `json:"config,omitempty"`

}

type UpgradeClusterAddonsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *UpgradeClusterAddonsResponseParams `json:"response,omitempty"`

}

type UpgradeClusterAddonsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskIds 每个组件的升级任务ID，顺序与请求中的addons一致。
    // 可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskIds []string `json:"taskIds,omitempty"`

}

// UninstallClusterAddonsRequest 
type UninstallClusterAddonsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // AddonNames 要卸载的组件名称。
    // 可通过调用 **DescribeClusterAddons** 获取。
    // 同一组件不能重复指定。
    AddonNames []string `json:"addonNames,omitempty"`

    // ClientToken 保证请求幂等性的客户端令牌，由您生成，最长64个字符，只能包含ASCII可打印字符，区分大小写，同一账号下同一接口内唯一。
    // 不传时不做幂等校验。
    // 使用相同的令牌与相同的参数重试时，返回首次成功请求的结果，不会重复执行；令牌相同而参数不同时返回 `INVALID_PARAMETER_CLIENT_TOKEN_REUSED`；首次请求仍在处理中时返回 `OPERATION_DENIED_REQUEST_IN_PROGRESS`，请稍后用同一令牌重试。
    // 只记录成功的请求：请求返回错误后可以用同一令牌重新提交。
    // 令牌至少保留24小时。
    // 受理后异步任务失败时，相同令牌仍返回原结果，需要重新执行时请使用新的令牌。
    ClientToken *string `json:"clientToken,omitempty"`

}

type UninstallClusterAddonsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *UninstallClusterAddonsResponseParams `json:"response,omitempty"`

}

type UninstallClusterAddonsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskIds 每个组件的卸载任务ID，顺序与请求中的addonNames一致。
    // 可通过调用 **DescribeClusterTaskDetail** 查询进度。
    TaskIds []string `json:"taskIds,omitempty"`

}

// DescribeClusterTasksRequest 
type DescribeClusterTasksRequest struct {
    *common.BaseRequest

    // ClusterIds 集群ID列表，最多100个，查询这些集群的任务。
    ClusterIds []string `json:"clusterIds,omitempty"`

    // TaskIds 根据任务ID列表过滤。
    TaskIds []string `json:"taskIds,omitempty"`

    // TaskTypes 根据任务类型过滤，满足任一即可。
    TaskTypes []string `json:"taskTypes,omitempty"`

    // TaskStatus 根据任务状态过滤。
    TaskStatus *string `json:"taskStatus,omitempty"`

    // TargetIds 根据任务作用对象的ID过滤（集群ID、节点池ID或组件名，与返回的targetId对应），满足任一即可。
    TargetIds []string `json:"targetIds,omitempty"`

    // TargetName 根据任务作用对象的名称或ID过滤，名称或ID包含所填内容即可命中。
    // 名称与返回的targetName对应，ID与返回的targetId对应；忽略大小写和首尾空格。
    // 与targetIds同时传时需同时满足。
    TargetName *string `json:"targetName,omitempty"`

    // StartTime 根据任务创建时间过滤的起始时间（含），UTC。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 根据任务创建时间过滤的结束时间（含），UTC。
    // 不得早于startTime。
    EndTime *string `json:"endTime,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClusterTasksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterTasksResponseParams `json:"response,omitempty"`

}

type DescribeClusterTasksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 任务结果集，按创建时间倒序。
    DataSet []*TaskInfo `json:"dataSet,omitempty"`

}

// TaskInfo 集群任务信息。
type TaskInfo struct {

    // TaskId 任务ID。
    TaskId *string `json:"taskId,omitempty"`

    // TaskType 任务类型。
    TaskType *string `json:"taskType,omitempty"`

    // TaskStatus 任务状态。
    TaskStatus *string `json:"taskStatus,omitempty"`

    // TargetType 任务作用对象类型。
    TargetType *string `json:"targetType,omitempty"`

    // TargetId 任务作用对象ID：集群任务为集群ID，节点池任务为节点池ID，组件任务为组件名。
    TargetId *string `json:"targetId,omitempty"`

    // TargetName 关联资源的展示名：集群任务为集群名，节点池任务为节点池名，组件任务为组件的展示名（没有展示名时为组件名）。
    // 取不到时为null。
    TargetName *string `json:"targetName,omitempty"`

    // Initiator 任务发起方。
    Initiator *string `json:"initiator,omitempty"`

    // ParentTaskId 派生出本任务的父任务ID，如创建集群派生的组件安装任务；否则为null。
    ParentTaskId *string `json:"parentTaskId,omitempty"`

    // CurrentStage 当前阶段名。
    CurrentStage *string `json:"currentStage,omitempty"`

    // Progress 任务进度，取值0～100，按已完成的阶段计算：创建集群时控制面阶段占50%，其余阶段平分剩下的50%；其他任务各阶段平分。
    // 任务成功时为100。
    Progress *int `json:"progress,omitempty"`

    // ErrorCode 失败时的错误码。
    ErrorCode *string `json:"errorCode,omitempty"`

    // ErrorMessage 失败时的错误信息：一句话说明失败原因，取当前语言。
    ErrorMessage *string `json:"errorMessage,omitempty"`

    // ErrorDetail 失败时云产品返回的错误码与原始信息，仅云产品接口被拒绝时有值；原始信息是云产品默认语言的固定文本，不随请求语言变化。
    // 其余为null。
    ErrorDetail *string `json:"errorDetail,omitempty"`

    // ErrorHint 失败时的处理建议：下一步该怎么做，取当前语言。
    // 没有建议时为null。
    ErrorHint *string `json:"errorHint,omitempty"`

    // ErrorAction 失败后建议用户做的动作：`SUBMIT_TICKET` 表示需要提交工单处理；`OPEN_QUOTA_CENTER` 表示配额不足，应前往配额中心提额，`errorActionParam` 为配额 key；`OPEN_RECHARGE` 表示账户余额不足，需要充值。
    // 没有动作时为null。
    ErrorAction *string `json:"errorAction,omitempty"`

    // ErrorActionText 动作按钮文案，取当前语言。
    // 没有动作时为null。
    ErrorActionText *string `json:"errorActionText,omitempty"`

    // ErrorActionParam 动作参数：`OPEN_QUOTA_CENTER` 时为配额中心里对应的配额 key，无法对应到具体配额项时为null；其余动作为null。
    ErrorActionParam *string `json:"errorActionParam,omitempty"`

    // CreateTime 任务创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // UpdateTime 任务最近更新时间。
    UpdateTime *string `json:"updateTime,omitempty"`

    // StartTime 任务实际开始执行的时间。
    // 尚未开始时为null。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 任务进入终态（成功、部分成功或失败）的时间。
    // 尚未结束时为null。
    EndTime *string `json:"endTime,omitempty"`

}

// DescribeClusterTaskDetailRequest 
type DescribeClusterTaskDetailRequest struct {
    *common.BaseRequest

    // TaskId 任务ID。
    // 可通过调用 **DescribeClusterTasks** 获取。
    TaskId *string `json:"taskId,omitempty"`

}

type DescribeClusterTaskDetailResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterTaskDetailResponseParams `json:"response,omitempty"`

}

type DescribeClusterTaskDetailResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Task 任务信息。
    Task *TaskInfo `json:"task,omitempty"`

    // Parameters 任务的入参快照（JSON字符串），只含用户请求的参数（如创建集群时的请求参数，含系统补齐的默认值），不含平台内部参数与敏感数据。
    // 内容随任务类型不同；没有可公开参数的任务为null。
    Parameters *string `json:"parameters,omitempty"`

    // Stages 按执行顺序返回的全部阶段（含未开始的阶段）。
    Stages []*TaskStage `json:"stages,omitempty"`

}

// TaskStage 集群任务的阶段。
type TaskStage struct {

    // StageName 阶段名，如CreateNetwork、CreateApiEndpoint、CreateControlPlane、ConfigureCluster。
    StageName *string `json:"stageName,omitempty"`

    // StageStatus 阶段状态。
    StageStatus *string `json:"stageStatus,omitempty"`

    // Message 阶段失败时的错误信息。
    Message *string `json:"message,omitempty"`

    // Outputs 阶段产出，如CreateNetwork产出的vpcId、subnetId、securityGroupId。
    // 阶段未完成时为null。
    Outputs []*TaskStageOutput `json:"outputs,omitempty"`

    // StartTime 阶段开始时间。
    // 未开始时为null。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 阶段结束时间。
    // 未结束时为null。
    EndTime *string `json:"endTime,omitempty"`

}

// TaskStageOutput 集群任务阶段的产出项。
type TaskStageOutput struct {

    // Key 产出项名称，如vpcId、subnetId、securityGroupId。
    Key *string `json:"key,omitempty"`

    // Value 产出项的值。
    Value *string `json:"value,omitempty"`

}

// DescribeClusterRolesRequest 
type DescribeClusterRolesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    // 传入后，返回结果中同时包含该集群里已有的自定义角色；不传只返回预置角色。
    ClusterId *string `json:"clusterId,omitempty"`

    // Namespace 命名空间。
    // 与 clusterId 同时传入时，额外返回该命名空间里已有的命名空间级自定义角色；不传只返回集群级的自定义角色。
    Namespace *string `json:"namespace,omitempty"`

}

type DescribeClusterRolesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterRolesResponseParams `json:"response,omitempty"`

}

type DescribeClusterRolesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Roles 可授予的角色：预置角色在前，其后是集群里已有的自定义角色。
    Roles []*ClusterRoleInfo `json:"roles,omitempty"`

    // CustomRolesAvailable 自定义角色是否查询成功。
    // 集群暂时连不上时为 false，此时 roles 只含预置角色。
    CustomRolesAvailable *bool `json:"customRolesAvailable,omitempty"`

}

// ClusterRoleInfo 可授予的角色。
type ClusterRoleInfo struct {

    // RoleId 角色ID。
    // 预置角色为平台预置的角色ID；自定义角色是集群里已有的角色名。
    RoleId *string `json:"roleId,omitempty"`

    // RoleName 角色名称；自定义角色与角色ID相同。
    RoleName *string `json:"roleName,omitempty"`

    // Description 角色说明；自定义角色为空。
    Description *string `json:"description,omitempty"`

    // Custom 是否为集群里已有的自定义角色。
    Custom *bool `json:"custom,omitempty"`

    // RoleKind 角色在集群里的种类。
    // 预置角色恒为 CLUSTER_ROLE；ROLE 是命名空间级角色，授权时必须指定命名空间。
    RoleKind *string `json:"roleKind,omitempty"`

    // Namespace 命名空间级自定义角色所在的命名空间。
    Namespace *string `json:"namespace,omitempty"`

}

// DescribeClusterNamespacesRequest 
type DescribeClusterNamespacesRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

}

type DescribeClusterNamespacesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterNamespacesResponseParams `json:"response,omitempty"`

}

type DescribeClusterNamespacesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Namespaces 集群里的命名空间，按名称排序。
    Namespaces []*ClusterNamespaceInfo `json:"namespaces,omitempty"`

    // Truncated 命名空间过多时只返回了前面一部分。
    Truncated *bool `json:"truncated,omitempty"`

    // NamespacesAvailable 当前用户是否有权限读取该集群的命名空间。
    // false 时 namespaces 为空。
    NamespacesAvailable *bool `json:"namespacesAvailable,omitempty"`

    // AllNamespacesGrantable 当前用户能否对该集群做集群级授权（即授权给“所有命名空间”）。
    // false 时不应提供“所有命名空间”选项。
    AllNamespacesGrantable *bool `json:"allNamespacesGrantable,omitempty"`

}

// ClusterNamespaceInfo 命名空间。
type ClusterNamespaceInfo struct {

    // Name 命名空间名称。
    Name *string `json:"name,omitempty"`

    // Phase 命名空间状态。
    // 正在删除（Terminating）的命名空间不返回，所以目前恒为 Active。
    Phase *string `json:"phase,omitempty"`

}

// DescribeClusterUserPermissionsRequest 
type DescribeClusterUserPermissionsRequest struct {
    *common.BaseRequest

    // UserId 用户ID，查询该用户在您可访问的集群上的授权（受资源组权限限制）。
    // 与 clusterId 二选一。
    UserId *string `json:"userId,omitempty"`

    // ClusterId 集群ID，查询该集群上全部用户的授权。
    // 与 userId 二选一。
    ClusterId *string `json:"clusterId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClusterUserPermissionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterUserPermissionsResponseParams `json:"response,omitempty"`

}

type DescribeClusterUserPermissionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 授权结果集，按创建时间倒序。
    DataSet []*ClusterUserPermissionInfo `json:"dataSet,omitempty"`

}

// ClusterUserPermissionInfo 用户在集群上的一项授权。
type ClusterUserPermissionInfo struct {

    // BindingId 授权ID，撤销授权时使用。
    BindingId *string `json:"bindingId,omitempty"`

    // UserId 被授权用户ID。
    UserId *string `json:"userId,omitempty"`

    // UserName 被授权用户的用户名。
    UserName *string `json:"userName,omitempty"`

    // Email 被授权用户的邮箱。
    Email *string `json:"email,omitempty"`

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // ClusterName 集群名称；集群已删除时为空。
    ClusterName *string `json:"clusterName,omitempty"`

    // Namespace 命名空间；为空表示集群级授权。
    Namespace *string `json:"namespace,omitempty"`

    // RoleId 角色ID。
    RoleId *string `json:"roleId,omitempty"`

    // RoleKind 角色种类。
    // 预置角色恒为 CLUSTER_ROLE；ROLE 是集群里已有的命名空间级自定义角色。
    RoleKind *string `json:"roleKind,omitempty"`

    // Custom 是否集群里已有的自定义角色；预置角色为 false。
    // 重新授权时据此决定是否带 roleKind。
    Custom *bool `json:"custom,omitempty"`

    // RoleName 角色名称；自定义角色与角色ID相同；预置角色已下线时为空。
    RoleName *string `json:"roleName,omitempty"`

    // BindingStatus 授权状态。
    // PENDING：已受理，尚未生效；ACTIVE：已生效；FAILED：授权失败，可重新提交；REVOKING：撤销中，权限不应再被视为有效。
    BindingStatus *string `json:"bindingStatus,omitempty"`

    // FailCode 最近一次失败的原因分类，仅失败或撤销未完成时返回，不含底层错误详情。
    FailCode *string `json:"failCode,omitempty"`

    // CreateTime 授权创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// DescribeClusterUsersRequest 
type DescribeClusterUsersRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID，只统计该集群上的授权。
    // 不传则统计您可访问的全部集群上的授权（受资源组权限限制）。
    ClusterId *string `json:"clusterId,omitempty"`

    // UserId 用户ID，只查询该用户。
    UserId *string `json:"userId,omitempty"`

    // Keyword 搜索关键字，按用户名或邮箱模糊匹配（也可填用户ID）。
    // 与 userId 同时给出时取交集。
    Keyword *string `json:"keyword,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为 20，最大为 100。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为 1，最大为 1000000。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeClusterUsersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeClusterUsersResponseParams `json:"response,omitempty"`

}

type DescribeClusterUsersResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的用户总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 用户结果集，按最近一次授权的时间倒序。
    DataSet []*AuthorizedUserInfo `json:"dataSet,omitempty"`

}

// AuthorizedUserInfo 在集群上有授权的用户。
type AuthorizedUserInfo struct {

    // UserId 用户ID。
    UserId *string `json:"userId,omitempty"`

    // UserName 用户名。
    UserName *string `json:"userName,omitempty"`

    // Email 用户邮箱。
    Email *string `json:"email,omitempty"`

    // PermissionCount 该用户的授权数量，含尚未生效、失败和撤销中的；创建集群时自动授予的不计。
    PermissionCount *int `json:"permissionCount,omitempty"`

    // ClusterCount 该用户有授权的集群数量。
    ClusterCount *int `json:"clusterCount,omitempty"`

    // LastGrantTime 最近一次授权的创建时间。
    LastGrantTime *string `json:"lastGrantTime,omitempty"`

}

// GrantClusterPermissionsRequest 
type GrantClusterPermissionsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // UserIds 被授权用户ID。
    // 同一用户不能重复指定。
    UserIds []string `json:"userIds,omitempty"`

    // Permissions 授予的权限，每个用户都会获得这里列出的全部权限。
    // 同一命名空间与角色不能重复指定。
    Permissions []*GrantPermissionItem `json:"permissions,omitempty"`

}

// GrantPermissionItem 授予的一项权限。
type GrantPermissionItem struct {

    // Namespace 命名空间。
    // 为空表示集群级授权，权限覆盖整个集群；不为空则只在该命名空间内生效。
    Namespace *string `json:"namespace,omitempty"`

    // RoleId 角色ID。
    // 预置角色传 **DescribeClusterRoles** 返回的角色ID；集群里已有的自定义角色传其名称，并同时传 roleKind。
    RoleId *string `json:"roleId,omitempty"`

    // RoleKind 自定义角色在集群里的种类，仅授予自定义角色时传；预置角色不传。
    // ROLE 须同时指定 namespace，且该角色在该命名空间内；选择整个集群（namespace 为空）时只能授予 CLUSTER_ROLE。
    RoleKind *string `json:"roleKind,omitempty"`

}

type GrantClusterPermissionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *GrantClusterPermissionsResponseParams `json:"response,omitempty"`

}

type GrantClusterPermissionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 授权任务ID。
    // 所请求的权限都已生效或正在受理时没有需要执行的授权，此时为空。
    TaskId *string `json:"taskId,omitempty"`

}

// RevokeClusterPermissionsRequest 
type RevokeClusterPermissionsRequest struct {
    *common.BaseRequest

    // ClusterId 集群ID。
    ClusterId *string `json:"clusterId,omitempty"`

    // BindingIds 要撤销的授权ID，可通过调用 **DescribeClusterUserPermissions** 获取。
    // 授权必须属于该集群。
    BindingIds []string `json:"bindingIds,omitempty"`

}

type RevokeClusterPermissionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *RevokeClusterPermissionsResponseParams `json:"response,omitempty"`

}

type RevokeClusterPermissionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TaskId 撤销任务ID；请求的授权全是授权失败（FAILED）的行时，这些行直接删除，没有任务，此时为空。
    TaskId *string `json:"taskId,omitempty"`

}

