package zec

import "github.com/zenlayer/zenlayercloud-sdk-go/zenlayercloud/common"


// DescribeZonesRequest 
type DescribeZonesRequest struct {
    *common.BaseRequest

    // ZoneIds 根据可用区ID过滤。
    ZoneIds []string `json:"zoneIds,omitempty"`

}

type DescribeZonesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeZonesResponseParams `json:"response,omitempty"`

}

// DescribeZonesResponseParams 
type DescribeZonesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ZoneSet 可用区列表。
    ZoneSet []*ZoneInfo `json:"zoneSet,omitempty"`

}

// ZoneInfo 可用区的基本信息。
type ZoneInfo struct {

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // RegionId 可用区所在的节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // ZoneName 可用区名称。
    ZoneName *string `json:"zoneName,omitempty"`

    // Deprecated: SupportSecurityGroup 已废弃，请不要使用。
    // SupportSecurityGroup 可用区是否支持安全组。
    // 该字段已废弃，当前所有节点均支持安全组。
    SupportSecurityGroup *bool `json:"supportSecurityGroup,omitempty"`

    // TimeZone 可用区所在的时区。
    TimeZone *string `json:"timeZone,omitempty"`

    // CityName 可用区所在的城市名称。
    CityName *string `json:"cityName,omitempty"`

    // CityCode 城市三字码。
    CityCode *string `json:"cityCode,omitempty"`

    // CountryCode 可用区所在的国家，ISO 3166-1 alpha-2两字母代码（如US、JP）。
    CountryCode *string `json:"countryCode,omitempty"`

    // CountryName 可用区所在的国家名称。
    CountryName *string `json:"countryName,omitempty"`

    // SupportHaVip 可用区是否支持高可用虚拟IP（HaVip）。
    SupportHaVip *bool `json:"supportHaVip,omitempty"`

}

// DescribeRegionsRequest 
type DescribeRegionsRequest struct {
    *common.BaseRequest

    // RegionIds 根据节点ID过滤。
    RegionIds []string `json:"regionIds,omitempty"`

}

type DescribeRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeRegionsResponseParams `json:"response,omitempty"`

}

// DescribeRegionsResponseParams 
type DescribeRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionSet 节点列表。
    RegionSet []*RegionItem `json:"regionSet,omitempty"`

}

// RegionItem 节点的基本信息。
type RegionItem struct {

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // RegionName 节点名称。
    RegionName *string `json:"regionName,omitempty"`

    // Location 节点所在城市。
    // 例如 asia-east-1 对应 Shanghai。
    // 区域配置缺失时为null。
    Location *string `json:"location,omitempty"`

    // WideRegionName 节点所属大区的标识。
    // 例如 EMEA。
    WideRegionName *string `json:"wideRegionName,omitempty"`

    // WideRegionTitle 节点所属大区的展示名。
    // 例如 Europe and Middle East。
    WideRegionTitle *string `json:"wideRegionTitle,omitempty"`

    // AdministrativeRegion 节点所属的行政区划。
    // 区域配置缺失时为null。
    AdministrativeRegion *string `json:"administrativeRegion,omitempty"`

}

// DescribeZoneInstanceConfigInfosRequest 
type DescribeZoneInstanceConfigInfosRequest struct {
    *common.BaseRequest

    // ZoneId 要查询的可用区ID。
    // 例如：asia-east-1a。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 要查询的实例规格。
    // 例如：z2a.cpu.1。
    InstanceType *string `json:"instanceType,omitempty"`

}

type DescribeZoneInstanceConfigInfosResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeZoneInstanceConfigInfosResponseParams `json:"response,omitempty"`

}

// DescribeZoneInstanceConfigInfosResponseParams 
type DescribeZoneInstanceConfigInfosResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceTypeQuotaSet 实例规格信息。
    InstanceTypeQuotaSet []*InstanceTypeQuotaItem `json:"instanceTypeQuotaSet,omitempty"`

}

// InstanceTypeQuotaItem 描述实例规格的售卖信息。
type InstanceTypeQuotaItem struct {

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 实例规格ID。
    InstanceType *string `json:"instanceType,omitempty"`

    // InstanceTypeName 实例规格的名称。
    InstanceTypeName *string `json:"instanceTypeName,omitempty"`

    // CpuCount CPU核数。
    // 单位：核。
    CpuCount *int `json:"cpuCount,omitempty"`

    // Memory 实例内存容量。
    // 单位：GiB。
    Memory *int `json:"memory,omitempty"`

    // Bps 单张网卡的带宽上限。单位：比特/秒。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 单张网卡的收发包上限。单位：个/秒。
    Pps *int64 `json:"pps,omitempty"`

    // InternetMaxBandwidthOutLimit 最大出口带宽限制。
    InternetMaxBandwidthOutLimit *int `json:"internetMaxBandwidthOutLimit,omitempty"`

    // WithStock 是否有库存。
    WithStock *bool `json:"withStock,omitempty"`

    // InternetChargeTypes 支持的网络计费类型。
    InternetChargeTypes []string `json:"internetChargeTypes,omitempty"`

}

// DescribeVmInventoryCapacityRequest 
type DescribeVmInventoryCapacityRequest struct {
    *common.BaseRequest

    // RegionIds 节点ID列表，格式如asia-north-1。
    // 不传则返回全部节点。
    // 可通过调用 **DescribeRegions** 获取。
    RegionIds []string `json:"regionIds,omitempty"`

}

type DescribeVmInventoryCapacityResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVmInventoryCapacityResponseParams `json:"response,omitempty"`

}

// DescribeVmInventoryCapacityResponseParams 
type DescribeVmInventoryCapacityResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Remark 库存容量档位说明，描述各档位对应的可售核数范围。
    Remark *string `json:"remark,omitempty"`

    // DataSet 各节点库存容量列表。
    DataSet []*VmRegionCapacityItem `json:"dataSet,omitempty"`

}

// VmRegionCapacityItem 节点库存容量信息。
type VmRegionCapacityItem struct {

    // RegionId 节点ID，格式如asia-north-1。
    RegionId *string `json:"regionId,omitempty"`

    // Capacity 该节点整体库存容量级别。
    // 库存容量根据所有机型可售核数定义，不包含内存、存储或其他资源因素。
    Capacity *string `json:"capacity,omitempty"`

    // InstanceTypes 各实例类型的库存容量明细，不含库存为0的条目。
    InstanceTypes []*InstanceTypeCapacityItem `json:"instanceTypes,omitempty"`

}

// InstanceTypeCapacityItem 实例类型库存容量明细。
type InstanceTypeCapacityItem struct {

    // InstanceType CPU实例类型，如z2a、z2i、z4a。
    InstanceType *string `json:"instanceType,omitempty"`

    // GpuSpec GPU型号，如z4a.g.C49。
    // 仅GPU实例返回此字段。
    GpuSpec *string `json:"gpuSpec,omitempty"`

    // Capacity 该实例类型的库存容量级别。
    // 库存容量根据所有机型可售核数定义，不包含内存、存储或其他资源因素。
    Capacity *string `json:"capacity,omitempty"`

}

type DescribeTimeZonesRequest struct {
    *common.BaseRequest

}

type DescribeTimeZonesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeTimeZonesResponseParams `json:"response,omitempty"`

}

// DescribeTimeZonesResponseParams 
type DescribeTimeZonesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TimeZones 所有的时区。
    TimeZones []string `json:"timeZones,omitempty"`

}

// InquiryPriceCreateInstanceRequest 
type InquiryPriceCreateInstanceRequest struct {
    *common.BaseRequest

    // ZoneId 可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 实例机型。
    // 普通实例取值可通过 **DescribeZoneInstanceConfigInfos** 获得；GPU实例取值可通过 **DescribeZoneGpuInstanceConfigInfos** 获得。
    InstanceType *string `json:"instanceType,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 公网IPv4的线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType 公网IPv4的线路类型。当`internetChargeType`有值时必填。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // InternetChargeType 公网IP的网络计费类型。如果不指定，则不会询价公网IP。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // TrafficPackageSize 流量包订购大小。
    // 单位为TB。
    // 该值必须在`internetChargeType = ByTrafficPackage`时才会生效。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // Bandwidth 公网出带宽上限。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // InstanceCount 实例数量。
    InstanceCount *int `json:"instanceCount,omitempty"`

    // SystemDisk 系统盘相关信息。
    SystemDisk *SystemDisk `json:"systemDisk,omitempty"`

    // DataDisk 数据盘相关信息。只能配置1块数据盘，配置多块数据盘请使用`dataDisks`；同时指定时以`dataDisks`为准。
    DataDisk *DataDisk `json:"dataDisk,omitempty"`

    // DataDisks 数据盘相关信息，支持传入多块数据盘。
    // 若不指定该参数，则回退使用`dataDisk`。
    DataDisks []*DataDisk `json:"dataDisks,omitempty"`

    // LocalDisks 本地盘相关信息。
    // 若不指定该参数，则不询价本地盘。
    // 可售规格可通过调用 **DescribeLocalDiskSpecs** 获取。
    LocalDisks []*LocalDisk `json:"localDisks,omitempty"`

}

// SystemDisk 描述系统盘的基本信息。
type SystemDisk struct {

    // DiskId 系统盘ID。
    // 该参数仅作为 **DescribeInstances** 等查询类接口的返回参数，不可用于 **CreateZecInstances** 等写接口的入参。
    DiskId *string `json:"diskId,omitempty"`

    // DiskSize 系统盘大小。
    // 单位：GiB。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskCategory 云硬盘种类。
    // Basic NVMe SSD: 经济型NVMe SSD。
    // Standard NVMe SSD: 标准型NVMe SSD。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // BurstingEnabled 是否开启性能突发。
    BurstingEnabled *bool `json:"burstingEnabled,omitempty"`

}

// DataDisk 描述了数据盘的信息。
type DataDisk struct {

    // DiskId 数据盘ID。
    // 该参数仅作为 **DescribeInstances** 等查询类接口的返回参数，不可用于 **CreateZecInstances** 等写接口的入参。
    DiskId *string `json:"diskId,omitempty"`

    // DiskName 云盘的名称。
    // 该参数仅作为 **DescribeInstances** 等查询类接口的返回参数。
    DiskName *string `json:"diskName,omitempty"`

    // DiskSize 数据盘大小。
    // 单位：GiB。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskAmount 数据盘数量。
    // 该参数仅用于 **CreateZecInstances**、**InquiryPriceCreateInstance** 等接口的入参。
    DiskAmount *int `json:"diskAmount,omitempty"`

    // Portable 云硬盘是否可卸载。
    // 该参数仅作为查询类接口的返回参数，不用于入参。
    // `true`：不随实例删除而删除；`false`：随实例删除而删除。
    Portable *bool `json:"portable,omitempty"`

    // BurstingEnabled 是否开启性能突发。
    BurstingEnabled *bool `json:"burstingEnabled,omitempty"`

    // DiskCategory 云硬盘种类。
    // Basic NVMe SSD: 经济型NVMe SSD。
    // Standard NVMe SSD: 标准型NVMe SSD。
    DiskCategory *string `json:"diskCategory,omitempty"`

}

// LocalDisk 描述了本地盘的信息。
type LocalDisk struct {

    // DiskId 本地盘ID。
    // 该参数仅作为 **DescribeInstances** 等查询类接口的返回参数，不可用于 **CreateZecInstances** 等写接口的入参。
    DiskId *string `json:"diskId,omitempty"`

    // DiskName 本地盘的名称。
    // 该参数仅作为 **DescribeInstances** 等查询类接口的返回参数。
    DiskName *string `json:"diskName,omitempty"`

    // DiskSize 本地盘大小。
    // 单位：GiB。
    // 只能取可用区支持的固定容量档位，可通过调用 **DescribeLocalDiskSpecs** 获取。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskAmount 本地盘数量。
    // 该参数仅用于 **CreateZecInstances**、**InquiryPriceCreateInstance** 等接口的入参。
    DiskAmount *int `json:"diskAmount,omitempty"`

    // DiskCategory 本地盘种类。
    // 可通过调用 **DescribeLocalDiskSpecs** 获取可用区支持的种类。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // HostFailurePolicy 本地盘的灾难处理策略，即宿主机发生灾难时本地盘数据与实例的处理方式。
    // 该参数仅用于 **CreateZecInstances** 的入参。
    // 同一实例的所有本地盘必须取相同的值。
    // 默认值：`DISCARD_DATA_AND_RECOVER`。
    HostFailurePolicy *string `json:"hostFailurePolicy,omitempty"`

}

type InquiryPriceCreateInstanceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateInstanceResponseParams `json:"response,omitempty"`

}

// InquiryPriceCreateInstanceResponseParams 
type InquiryPriceCreateInstanceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SpecPrice 规格的价格。
    SpecPrice *PriceItem `json:"specPrice,omitempty"`

    // GpuPrice GPU规格的价格。
    GpuPrice *PriceItem `json:"gpuPrice,omitempty"`

    // AcceleratorPrice 加速卡规格的价格。
    AcceleratorPrice *PriceItem `json:"acceleratorPrice,omitempty"`

    // Ipv4Price 公网IPv4的保留价格。仅当`internetChargeType`有值时返回。
    Ipv4Price *PriceItem `json:"ipv4Price,omitempty"`

    // Ipv4BandwidthPrice 公网IPv4的带宽价格。仅当`internetChargeType`有值时返回。
    Ipv4BandwidthPrice *PriceItem `json:"ipv4BandwidthPrice,omitempty"`

    // Ipv4BandwidthPrices 各流量方向的IPv4带宽价格明细。
    // 仅当`internetChargeType`有值时返回。
    // PathBasedBandwidthIP线路返回多项（ipv4BandwidthPrice为null）；其他线路该字段为null，带宽价格见ipv4BandwidthPrice。
    Ipv4BandwidthPrices []*BandwidthPriceResponseItem `json:"ipv4BandwidthPrices,omitempty"`

    // Ipv6Price 公网IPv6的价格。仅当`internetChargeType`有值时返回。
    Ipv6Price *PriceItem `json:"ipv6Price,omitempty"`

    // Ipv6BandwidthPrice 公网IPv6的带宽价格。仅当`internetChargeType`有值时返回。
    Ipv6BandwidthPrice *PriceItem `json:"ipv6BandwidthPrice,omitempty"`

    // SystemDiskPrice 系统盘的价格。
    SystemDiskPrice *PriceItem `json:"systemDiskPrice,omitempty"`

    // DataDiskPrice 数据盘的价格。仅当配置1块数据盘时返回。完整价格明细见`dataDiskPrices`。
    DataDiskPrice *PriceItem `json:"dataDiskPrice,omitempty"`

    // DataDiskPrices 数据盘的价格明细，与请求中的`dataDisks`按顺序一一对应。
    DataDiskPrices []*PriceItem `json:"dataDiskPrices,omitempty"`

    // LocalDiskPrices 本地盘的价格明细，与请求中的`localDisks`按顺序一一对应。
    // 仅当请求指定`localDisks`时返回。
    LocalDiskPrices []*PriceItem `json:"localDiskPrices,omitempty"`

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

// CreateZecInstancesRequest 
type CreateZecInstancesRequest struct {
    *common.BaseRequest

    // ZoneId 可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // ImageId 指定有效的镜像ID。
    // 可以通过调用 **DescribeImages** 从返回的imageId字段获取。
    ImageId *string `json:"imageId,omitempty"`

    // TimeZone 设置操作系统的时区。
    // 如果未指定，将使用区域所在的时区。
    TimeZone *string `json:"timeZone,omitempty"`

    // InstanceType 实例机型。
    // 普通实例取值可通过 **DescribeZoneInstanceConfigInfos** 获得；GPU实例取值可通过 **DescribeZoneGpuInstanceConfigInfos** 获得。
    InstanceType *string `json:"instanceType,omitempty"`

    // InstanceName 实例显示名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、英文句点(.)、下划线(_)、斜杠(/)和连字符(-)。
    // 且必须以数字或字母开头和结尾。
    // 购买多台实例，可以指定模式串[begin_number,bits]。
    // begin_number：有序数值的起始值，取值支持[0,99999]，默认值为0。
    // bits：有序数值所占的位数，取值支持[1,6]，默认值为6。
    // 注意模式串中不得有空格。
    // 购买1台时，例如server-[3,3]实例显示为server-003；购买2台时，实例显示名分别为server-003，server-004。
    // 支持指定多个模式串，如server-[3,3]-[1,1]。
    // 默认值为instance。
    InstanceName *string `json:"instanceName,omitempty"`

    // Password 实例的密码。
    // 与keyId必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 必须同时包含以下3类字符：大小写字母（a-z、A-Z）、数字（0-9）、特殊字符（~!@$^*-_=+）。
    Password *string `json:"password,omitempty"`

    // KeyId 密钥ID。
    // 与password必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 可调用 **ccs:DescribeKeyPairs** 来获得最新的密钥对信息。
    // 关联密钥后，就可以通过对应的私钥来访问实例；密钥与密码不能同时指定，同时Windows操作系统不支持指定密钥。
    // 示例值：key-YWD2QFOl。
    KeyId *string `json:"keyId,omitempty"`

    // NicNetworkType 网卡模式。
    NicNetworkType *string `json:"nicNetworkType,omitempty"`

    // InstanceCount 要创建的实例数量。
    InstanceCount *int `json:"instanceCount,omitempty"`

    // SystemDisk 实例系统盘配置信息。
    // 若不指定该参数，则按照系统默认值进行分配。
    // 即操作系统要求的最小大小。
    SystemDisk *SystemDisk `json:"systemDisk,omitempty"`

    // DataDisks 实例数据盘配置信息。若不指定该参数，则默认不额外购买数据盘。列表中每一项对应一块独立的数据盘，数据盘总数量受团队配额限制。
    DataDisks []*DataDisk `json:"dataDisks,omitempty"`

    // LocalDisks 实例本地盘配置信息。
    // 若不指定该参数，则不购买本地盘。
    // 本地盘只能在创建实例时购买，随实例删除而删除，不支持卸载、扩容和快照。
    // 列表中每一项对应一种规格，可通过`diskAmount`指定同规格的数量。
    // 可售规格可通过调用 **DescribeLocalDiskSpecs** 获取，本地盘数量与容量计入团队的云盘配额。
    LocalDisks []*LocalDisk `json:"localDisks,omitempty"`

    // SecurityGroupId 要配置在实例主网卡的安全组ID。
    // 目前只能关联1个安全组。
    // 如果未指定，会默认用VPC关联的安全组。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // PlacementGroupId 创建实例时加入的置放组ID。
    // 如不指定则不加入任何置放组。
    // 置放组须与实例所属可用区一致。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

    // SubnetId 子网ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // LanIp 分配的内网起始IP。
    // 如果该IP已被占用，则依次向后分配。
    LanIp *string `json:"lanIp,omitempty"`

    // EnableAgent 是否安装启动Agent。
    EnableAgent *bool `json:"enableAgent,omitempty"`

    // EnableIpForward 是否开启IP转发。
    EnableIpForward *bool `json:"enableIpForward,omitempty"`

    // InternetChargeType 公网IP的网络计费类型。
    // 如果不指定，则不会分配公网IP地址。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // TrafficPackageSize 流量包订购大小。
    // 单位为TB。
    // 该值必须在`internetChargeType = ByTrafficPackage`时才会生效。
    // 当`ipStackType`为`IPv4_IPv6`时，流量包大小作用于IPv4。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // Bandwidth 公网出带宽上限。
    // 单位：Mbps。
    // 当分配公网IP时需要指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // EipBindType 公网IP的绑定模式。
    // 当分配公网IP时需要指定。
    // 绑定网段(Block)型EIP时只能使用`Passthrough`，必须显式指定（不能省略，省略等价于`FullNat`会被拒绝）。
    EipBindType *string `json:"eipBindType,omitempty"`

    // EipIds 分配已有的EIP到实例上。
    // IP数量必须和创建的实例数量一致。
    // 如果指定该字段，则不会新建EIP，`networkLineType`等相关字段将不生效。
    // 请确保创建的网卡`ipStackType`包含`IPv4`。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 公网IPv4的线路类型。
    // 当分配公网IP时需要指定。
    // 请确保所选子网的堆栈类型支持`IPv4`。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // IpStackType 设置IP堆栈类型。
    // 如果不指定，当子网堆栈类型IPv4或IPv4_IPv6时，默认使用IPv4。
    IpStackType *string `json:"ipStackType,omitempty"`

    // NetworkLineType 公网IPv4的线路类型。
    // 当分配公网IP时需要指定。
    // 请确保所选子网的堆栈类型支持`IPv4`。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // ClusterId 公网IPv4/IPv6加入的共享带宽包ID。
    // 当网络计费方式是共享带宽包计费(`BandwidthCluster`)时需要指定。
    // 新建公网IPv4时，须为本账号下的共享带宽包，且其城市与线路须与实例所在节点及公网IPv4的线路类型(`networkLineType`)一致。
    ClusterId *string `json:"clusterId,omitempty"`

    // Ipv6ClusterId 公网IPv6加入的共享带宽包ID。
    // 网络计费方式是共享带宽包计费(`BandwidthCluster`)时且`ipStackType`设定为IPv4_IPv6时需要指定。
    // 如果不指定，则默认使用`clusterId`。
    // 该字段一般用于IPv4/IPv6所属不同共享带宽包。
    Ipv6ClusterId *string `json:"ipv6ClusterId,omitempty"`

    // ResourceGroupId 创建后实例所在的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // MarketingOptions 市场营销的相关选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建实例时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // UserData 实例初始化自定义脚本。
    // 需使用Base64编码后传入，解码后大小需小于64KiB。
    UserData *string `json:"userData,omitempty"`

    // InstanceOptions 实例选项配置。
    InstanceOptions *InstanceOptions `json:"instanceOptions,omitempty"`

    // DryRun 是否只预检本次请求。
    // 为`true`时只做受理校验（规格、镜像、子网余量、磁盘、配额、带宽、共享带宽包、库存等），不创建实例、不产生订单；校验不通过时返回对应错误码，通过时`orderNumber`为空、`instanceIdSet`与`instances`为空列表。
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

// Tag 描述一个标签键值对的信息。
type Tag struct {

    // Key 标签键。
    // 长度限制：1～64个字符。
    Key *string `json:"key,omitempty"`

    // Value 标签值。
    // 长度限制：1～64个字符。
    Value *string `json:"value,omitempty"`

}

// InstanceOptions 实例选项配置。
type InstanceOptions struct {

    // Deprecated: NestedVirtualization 已废弃，请不要使用。
    // NestedVirtualization 是否启用嵌套虚拟化。
    // 该功能已下线。
    NestedVirtualization *bool `json:"nestedVirtualization,omitempty"`

}

type CreateZecInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateZecInstancesResponseParams `json:"response,omitempty"`

}

// CreateZecInstancesResponseParams 
type CreateZecInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 订单编号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // InstanceIdSet 虚拟机实例ID列表。
    InstanceIdSet []string `json:"instanceIdSet,omitempty"`

    // Instances 随机器创建的数据盘id集合。
    // 如果请求中没有指定数据盘，返回空数组。
    Instances []*DiskWithInstance `json:"instances,omitempty"`

}

// DiskWithInstance 随机器创建的数据盘信息。
type DiskWithInstance struct {

    // InstanceId 实例ID。
    InstanceId *string `json:"instanceId,omitempty"`

    // DiskIdSet 随机器创建的数据盘ID集合。
    // 不包含本地盘。
    DiskIdSet []string `json:"diskIdSet,omitempty"`

    // LocalDiskIdSet 随机器创建的本地盘ID集合。
    // 如果请求中没有指定本地盘，返回空数组。
    LocalDiskIdSet []string `json:"localDiskIdSet,omitempty"`

}

// DescribeInstancesRequest 
type DescribeInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 根据实例ID列表进行筛选。
    // 最大不能超过100个。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // ZoneId 实例所属的可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // ImageId 镜像ID。
    // 可通过调用 **DescribeImages** 获取。
    ImageId *string `json:"imageId,omitempty"`

    // InstanceType 根据实例规格ID精确过滤，如`z2a.cpu.1`。
    // 取值与返回结果中的`instanceType`一致，可直接回传。
    InstanceType *string `json:"instanceType,omitempty"`

    // InstanceTypeSeries 根据实例的机型系列精确过滤，如`z2a`。
    // 一个机型系列下包含多种规格，指定后返回该系列下的全部实例。
    InstanceTypeSeries *string `json:"instanceTypeSeries,omitempty"`

    // Ipv4Address 根据实例关联的IPv4过滤。
    // 若指定为网段(CIDR)形式，掩码长度必须在20–31之间。
    Ipv4Address *string `json:"ipv4Address,omitempty"`

    // Ipv6Address 根据实例关联的IPv6信息过滤。
    Ipv6Address *string `json:"ipv6Address,omitempty"`

    // Status 根据实例的状态过滤。
    Status *string `json:"status,omitempty"`

    // Name 根据实例显示名称过滤。
    // 该字段支持模糊搜索。
    Name *string `json:"name,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInstancesResponseParams `json:"response,omitempty"`

}

// DescribeInstancesResponseParams 
type DescribeInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 实例列表的数据。
    DataSet []*InstanceInfo `json:"dataSet,omitempty"`

}

// InstanceInfo 描述虚拟机实例的信息。包括规格，状态，网卡等。
type InstanceInfo struct {

    // InstanceId 实例唯一ID。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceName 实例显示名称。
    InstanceName *string `json:"instanceName,omitempty"`

    // ZoneId 实例所属的可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 规格唯一ID。
    InstanceType *string `json:"instanceType,omitempty"`

    // Cpu CPU核数。
    // 单位：个。
    Cpu *int `json:"cpu,omitempty"`

    // Memory 内存容量。
    // 单位：GiB。
    Memory *int `json:"memory,omitempty"`

    // ImageId 镜像ID。
    ImageId *string `json:"imageId,omitempty"`

    // ImageName 镜像名称。
    ImageName *string `json:"imageName,omitempty"`

    // TimeZone 设置的系统时区信息。
    TimeZone *string `json:"timeZone,omitempty"`

    // NicNetworkType 网卡模式。
    NicNetworkType *string `json:"nicNetworkType,omitempty"`

    // Status 实例状态。
    Status *string `json:"status,omitempty"`

    // SystemDisk 系统盘信息。
    SystemDisk *SystemDisk `json:"systemDisk,omitempty"`

    // DataDisks 实例上挂载的数据盘信息。
    // 不包含本地盘，本地盘见`localDisks`。
    DataDisks []*DataDisk `json:"dataDisks,omitempty"`

    // LocalDisks 实例上的本地盘信息。
    // 本地盘随实例创建和删除，不支持卸载、扩容和快照。
    LocalDisks []*LocalDisk `json:"localDisks,omitempty"`

    // PublicIpAddresses 实例上公网IPv4列表。
    PublicIpAddresses []string `json:"publicIpAddresses,omitempty"`

    // PrivateIpAddresses 实例上内网IP列表。
    PrivateIpAddresses []string `json:"privateIpAddresses,omitempty"`

    // KeyId 安装的SSH密钥ID。
    KeyId *string `json:"keyId,omitempty"`

    // SubnetId 实例主网卡关联的子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // SecurityGroupId 实例主网卡关联的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // EnableAgent 是否开启QGA Agent。
    EnableAgent *bool `json:"enableAgent,omitempty"`

    // EnableAgentMonitor 是否开启QGA监控采集。
    EnableAgentMonitor *bool `json:"enableAgentMonitor,omitempty"`

    // EnableIpForward 是否开启IP转发。
    EnableIpForward *bool `json:"enableIpForward,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime 到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // ResourceGroupId 实例所属的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 实例所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Nics 实例上绑定的网卡信息。
    Nics []*NicInfo `json:"nics,omitempty"`

    // Tags 实例关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // LoadBalancerIds 实例上绑定的负载均衡ID列表。
    LoadBalancerIds []string `json:"loadBalancerIds,omitempty"`

    // PlacementGroupId 实例所属的置放组ID。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

    // InstanceOptions 实例选项配置。
    InstanceOptions *InstanceOptions `json:"instanceOptions,omitempty"`

}

// NicInfo 描述网卡的相关信息。
type NicInfo struct {

    // NicId 网卡的ID。
    NicId *string `json:"nicId,omitempty"`

    // Name 网卡的名称。
    Name *string `json:"name,omitempty"`

    // Status 网卡状态。
    Status *string `json:"status,omitempty"`

    // NicType 网卡类型。
    NicType *string `json:"nicType,omitempty"`

    // RegionId 所属节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // NicSubnetType 网卡的IP堆栈类型。
    NicSubnetType *string `json:"nicSubnetType,omitempty"`

    // PublicIpList 关联的公网IP。
    PublicIpList []string `json:"publicIpList,omitempty"`

    // PrivateIpList 关联的内网IP。
    PrivateIpList []string `json:"privateIpList,omitempty"`

    // PrimaryIpv4 主的内网IPv4地址。
    PrimaryIpv4 *string `json:"primaryIpv4,omitempty"`

    // PrimaryIpv6 网卡上的主IPv6地址。
    // 如果堆栈类型是V4,该值取值为空。
    PrimaryIpv6 *string `json:"primaryIpv6,omitempty"`

    // Ipv6Cidr 网卡上的IPv6地址。
    // 如果堆栈类型是V4,该值取值为空。
    Ipv6Cidr *string `json:"ipv6Cidr,omitempty"`

    // Ipv6CidrBlocks 网卡上的全部IPv6 CIDR。
    // `primaryIpv6`、`ipv6Cidr`取其中第一个的值。
    // 如果堆栈类型是V4,该值为空列表。
    Ipv6CidrBlocks []*NicIpv6CidrBlockInfo `json:"ipv6CidrBlocks,omitempty"`

    // SecondaryIpv4s 网卡上的辅助IPv4地址。
    SecondaryIpv4s []string `json:"secondaryIpv4s,omitempty"`

    // MacAddress 网卡的MAC地址。
    MacAddress *string `json:"macAddress,omitempty"`

    // InstanceId 所绑定的实例ID。
    InstanceId *string `json:"instanceId,omitempty"`

    // VpcId 所关联VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // SubnetId 所关联的子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // CreateTime 网卡的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // UpdateTime 网卡的更新时间。
    UpdateTime *string `json:"updateTime,omitempty"`

    // ResourceGroup 网卡所属的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // SecurityGroupId 网卡关联的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // Tags 该网卡关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// NicIpv6CidrBlockInfo 网卡上的一个IPv6 CIDR。
type NicIpv6CidrBlockInfo struct {

    // Ipv6Id IPv6的ID。
    // 仅公网IPv6有值。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // CidrBlock 网卡上的IPv6 CIDR，例如`2001:db8::/96`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // PrimaryIpv6 该IPv6 CIDR的主IPv6地址。
    PrimaryIpv6 *string `json:"primaryIpv6,omitempty"`

    // Ipv6Type IPv6的类型。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // SubnetIpv6CidrBlock 该IPv6 CIDR所属的子网IPv6网段。
    SubnetIpv6CidrBlock *string `json:"subnetIpv6CidrBlock,omitempty"`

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

// DescribeInstancesStatusRequest 
type DescribeInstancesStatusRequest struct {
    *common.BaseRequest

    // InstanceIds 要查询的实例ID列表。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // PageSize 分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 分页页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type DescribeInstancesStatusResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInstancesStatusResponseParams `json:"response,omitempty"`

}

// DescribeInstancesStatusResponseParams 
type DescribeInstancesStatusResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 实例状态数据。
    DataSet []*InstanceStatus `json:"dataSet,omitempty"`

}

// InstanceStatus 描述实例状态的信息。
type InstanceStatus struct {

    // InstanceId 实例的ID。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceStatus 实例的状态。
    InstanceStatus *string `json:"instanceStatus,omitempty"`

}

// ModifyInstancesAttributeRequest 
type ModifyInstancesAttributeRequest struct {
    *common.BaseRequest

    // InstanceIds 待修改属性的实例ID列表。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // InstanceName 实例名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、英文句点(.)、下划线(_)、斜杠(/)和连字符(-)，且必须以字母或数字开头和结尾。
    // 批量修改多台实例时，可以指定模式串[begin_number,bits]，按instanceIds列表的顺序依次编号。
    // begin_number：有序数值的起始值，取值支持[0,99999]。
    // bits：有序数值所占的位数，取值支持[1,6]，位数不足时前面补0，数值超出该位数时不截断。
    // 注意模式串中不得有空格。
    // 例如修改2台实例时，指定server-[3,3]，实例名称分别为server-003、server-004。
    // 支持指定多个模式串，如server-[3,3]-[1,1]。
    // 不指定模式串时，所有实例修改为同一名称。
    InstanceName *string `json:"instanceName,omitempty"`

}

type ModifyInstancesAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// StartInstancesRequest 
type StartInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 要启动的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

type StartInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *StartInstancesResponseParams `json:"response,omitempty"`

}

// StartInstancesResponseParams 
type StartInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceIds 启动失败的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

// StopInstancesRequest 
type StopInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 待关闭的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // ForceShutdown 是否强制关机。
    ForceShutdown *bool `json:"forceShutdown,omitempty"`

}

type StopInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *StopInstancesResponseParams `json:"response,omitempty"`

}

// StopInstancesResponseParams 
type StopInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceIds 操作失败的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

// RebootInstancesRequest 
type RebootInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 待重启虚拟机实例ID列表。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // ForceReboot 是否强制重启。
    ForceReboot *bool `json:"forceReboot,omitempty"`

}

type RebootInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *RebootInstancesResponseParams `json:"response,omitempty"`

}

// RebootInstancesResponseParams 
type RebootInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceIds 重启操作失败的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

// ResetInstancePasswordRequest 
type ResetInstancePasswordRequest struct {
    *common.BaseRequest

    // InstanceId 待操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // Password 密码。
    // 必须是8-16位。
    // 必须同时包含以下3类字符：大小写字母（a-z、A-Z）、数字（0-9）、特殊字符（~!@$^*-_=+）。
    Password *string `json:"password,omitempty"`

}

type ResetInstancePasswordResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ResetInstanceRequest 
type ResetInstanceRequest struct {
    *common.BaseRequest

    // InstanceId 要重装的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // Password 实例的新密码。
    // 与keyId必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 必须同时包含以下3类字符：大小写字母（a-z、A-Z）、数字（0-9）、特殊字符（~!@$^*-_=+）。
    Password *string `json:"password,omitempty"`

    // KeyId 密钥ID。
    // 与password必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 可调用 **ccs:DescribeKeyPairs** 来获得最新的密钥对信息。
    // 关联密钥后，就可以通过对应的私钥来访问实例；密钥与密码不能同时指定，同时Windows操作系统不支持指定密钥。
    // 示例值：key-YWD2QFOl。
    KeyId *string `json:"keyId,omitempty"`

    // ImageId 指定重装的镜像ID。
    // 可以通过调用 **DescribeImages** 从返回的imageId字段获取。
    // 如果不指定，会根据当前镜像进行重装。
    ImageId *string `json:"imageId,omitempty"`

    // Timezone 操作系统时区设置。
    Timezone *string `json:"timezone,omitempty"`

    // EnableAgent 是否启用QEMU Guest代理(QGA)。
    EnableAgent *bool `json:"enableAgent,omitempty"`

    // InstanceName 修改的实例名称。
    // 2～63个字符。
    // 仅支持输入字母、数字、英文句点(.)、下划线(_)、斜杠(/)和连字符(-)，且必须以字母或数字开头和结尾。
    InstanceName *string `json:"instanceName,omitempty"`

    // UserData 实例初始化自定义脚本，需使用Base64编码后传入，解码后大小需小于64KiB。
    UserData *string `json:"userData,omitempty"`

}

type ResetInstanceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ResetInstancesRequest 
type ResetInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 待重装的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // Password 实例的新密码。
    // 与keyId必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 必须同时包含以下3类字符：大小写字母（a-z、A-Z）、数字（0-9）、特殊字符（~!@$^*-_=+）。
    Password *string `json:"password,omitempty"`

    // KeyId 密钥ID。
    // 与password必须指定其中的一种（Windows和Generic类型的镜像无法指定密码和key）。
    // 可调用 **ccs:DescribeKeyPairs** 来获得最新的密钥对信息。
    // 关联密钥后，就可以通过对应的私钥来访问实例；密钥与密码不能同时指定，同时Windows操作系统不支持指定密钥。
    // 示例值：key-YWD2QFOl。
    KeyId *string `json:"keyId,omitempty"`

    // ImageId 指定重装的镜像ID。
    // 可以通过调用 **DescribeImages** 从返回的imageId字段获取。
    // 如果不指定，会根据当前镜像进行重装。
    ImageId *string `json:"imageId,omitempty"`

    // Timezone 操作系统时区设置。
    Timezone *string `json:"timezone,omitempty"`

    // EnableAgent 是否启用QEMU Guest代理(QGA)。
    EnableAgent *bool `json:"enableAgent,omitempty"`

    // InstanceName 修改的实例名称。
    // 2～63个字符。
    // 仅支持输入字母、数字、英文句点(.)、下划线(_)、斜杠(/)和连字符(-)，且必须以字母或数字开头和结尾。
    InstanceName *string `json:"instanceName,omitempty"`

    // UserData 实例初始化自定义脚本，需使用Base64编码后传入，解码后大小需小于64KiB。
    UserData *string `json:"userData,omitempty"`

}

type ResetInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ResetInstancesResponseParams `json:"response,omitempty"`

}

// ResetInstancesResponseParams 
type ResetInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceIds 重装操作失败的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

// StartIpForwardRequest 
type StartIpForwardRequest struct {
    *common.BaseRequest

    // InstanceId 要操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type StartIpForwardResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// StopIpForwardRequest 
type StopIpForwardRequest struct {
    *common.BaseRequest

    // InstanceId 要操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type StopIpForwardResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// StartAgentMonitorRequest 
type StartAgentMonitorRequest struct {
    *common.BaseRequest

    // InstanceId 要操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type StartAgentMonitorResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// StopAgentMonitorRequest 
type StopAgentMonitorRequest struct {
    *common.BaseRequest

    // InstanceId 要操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type StopAgentMonitorResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyInstanceTypeRequest 
type ModifyInstanceTypeRequest struct {
    *common.BaseRequest

    // InstanceId 要变更的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceType 变更的目标实例规格。
    // 普通实例取值可通过 **DescribeZoneInstanceConfigInfos** 获得；GPU实例取值可通过 **DescribeZoneGpuInstanceConfigInfos** 获得。
    InstanceType *string `json:"instanceType,omitempty"`

}

type ModifyInstanceTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ChangeNicNetworkTypeRequest 
type ChangeNicNetworkTypeRequest struct {
    *common.BaseRequest

    // InstanceId 待操作的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // NicNetworkType 要更改的网卡模式。
    NicNetworkType *string `json:"nicNetworkType,omitempty"`

}

type ChangeNicNetworkTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ReleaseInstancesRequest 
type ReleaseInstancesRequest struct {
    *common.BaseRequest

    // InstanceIds 要释放的实例ID列表。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // DependResource 释放实例时是否同步释放关联资源。
    // true：同步释放（默认）；false：仅释放实例本身，关联资源保留。
    DependResource *bool `json:"dependResource,omitempty"`

}

type ReleaseInstancesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ReleaseInstancesResponseParams `json:"response,omitempty"`

}

// ReleaseInstancesResponseParams 
type ReleaseInstancesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceIds 操作失败的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

}

// DescribeVncUrlRequest 
type DescribeVncUrlRequest struct {
    *common.BaseRequest

    // InstanceId 要查询的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type DescribeVncUrlResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVncUrlResponseParams `json:"response,omitempty"`

}

// DescribeVncUrlResponseParams 
type DescribeVncUrlResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Url VNC地址URL。
    Url *string `json:"url,omitempty"`

}

// DescribeInstanceMonitorDataRequest 
type DescribeInstanceMonitorDataRequest struct {
    *common.BaseRequest

    // InstanceId 实例唯一标识ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // MetricType 实例监控指标类型。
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

type DescribeInstanceMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInstanceMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeInstanceMonitorDataResponseParams 
type DescribeInstanceMonitorDataResponseParams struct {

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

// InquiryPriceModifyInstanceTypeRequest 
type InquiryPriceModifyInstanceTypeRequest struct {
    *common.BaseRequest

    // InstanceId 要变更规格的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceType 变更的目标实例规格。
    // 普通实例取值可通过 **DescribeZoneInstanceConfigInfos** 获得；GPU实例取值可通过 **DescribeZoneGpuInstanceConfigInfos** 获得。
    InstanceType *string `json:"instanceType,omitempty"`

}

type InquiryPriceModifyInstanceTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyInstanceTypeResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyInstanceTypeResponseParams 
type InquiryPriceModifyInstanceTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SpecPrice 变更后规格的价格。
    // VM实例变配时返回，GPU/加速卡实例变配时为null。
    SpecPrice *PriceItem `json:"specPrice,omitempty"`

    // GpuPrice 变更后GPU规格的价格。
    // GPU实例变配时返回，VM/加速卡实例变配时为null。
    GpuPrice *PriceItem `json:"gpuPrice,omitempty"`

    // AcceleratorPrice 变更后加速卡规格的价格。
    // 加速卡实例变配时返回，VM/GPU实例变配时为null。
    AcceleratorPrice *PriceItem `json:"acceleratorPrice,omitempty"`

    // SystemDiskPrice 系统盘的价格。
    SystemDiskPrice *PriceItem `json:"systemDiskPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 实例无订单时为null。
    PreviousPrices *InstanceTypePreviousPrices `json:"previousPrices,omitempty"`

}

// InstanceTypePreviousPrices 变更前各计费项当前生效的价格。
type InstanceTypePreviousPrices struct {

    // SpecPrice 变更前规格的价格。
    SpecPrice *PriceItem `json:"specPrice,omitempty"`

    // GpuPrice 变更前GPU规格的价格。
    GpuPrice *PriceItem `json:"gpuPrice,omitempty"`

    // AcceleratorPrice 变更前加速卡规格的价格。
    AcceleratorPrice *PriceItem `json:"acceleratorPrice,omitempty"`

    // SystemDiskPrice 变更前系统盘的价格。
    SystemDiskPrice *PriceItem `json:"systemDiskPrice,omitempty"`

}

// DescribeZoneGpuInstanceConfigInfosRequest 
type DescribeZoneGpuInstanceConfigInfosRequest struct {
    *common.BaseRequest

    // ZoneId 要查询的可用区ID。
    // 例如：na-us-la-2a。
    // 不传时返回所有可用区的GPU规格。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 要查询的GPU规格ID。
    // 例如：z3a.g.C49.c8m32.1。
    // 不传时返回所有规格。
    InstanceType *string `json:"instanceType,omitempty"`

}

type DescribeZoneGpuInstanceConfigInfosResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeZoneGpuInstanceConfigInfosResponseParams `json:"response,omitempty"`

}

// DescribeZoneGpuInstanceConfigInfosResponseParams 
type DescribeZoneGpuInstanceConfigInfosResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceTypeQuotaSet GPU规格售卖信息列表。
    InstanceTypeQuotaSet []*GpuInstanceTypeQuotaItem `json:"instanceTypeQuotaSet,omitempty"`

}

// GpuInstanceTypeQuotaItem 描述GPU规格在某可用区的售卖信息。
type GpuInstanceTypeQuotaItem struct {

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType GPU规格ID。
    // 例如：z3a.g.C49.c8m32.1。
    // 变更规格时将此值传入 **ModifyInstanceType** 的instanceType参数。
    InstanceType *string `json:"instanceType,omitempty"`

    // CpuCount CPU核数。
    // 单位：核。
    CpuCount *int `json:"cpuCount,omitempty"`

    // Memory 内存容量。
    // 单位：GiB。
    Memory *int `json:"memory,omitempty"`

    // GpuAmount GPU卡数。
    GpuAmount *int `json:"gpuAmount,omitempty"`

    // InstanceTypeName GPU规格描述。
    InstanceTypeName *string `json:"instanceTypeName,omitempty"`

    // Bps 单张网卡的带宽上限。
    // 单位：比特/秒。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 单张网卡的收发包上限。
    // 单位：个/秒。
    Pps *int64 `json:"pps,omitempty"`

    // InventoryCapacity GPU系列库存档位。
    // 表示该GPU系列在对应可用区所在区域的库存量级：`LIMITED`（小于1000）、`NORMAL`（1000–2000）、`SUFFICIENT`（2000–5000）、`ABUNDANT`（不小于5000）。
    // GPU实例数量远低于上述阈值，实际可用时通常为`LIMITED`。
    InventoryCapacity *string `json:"inventoryCapacity,omitempty"`

}

// DescribeZoneAcceleratorConfigInfosRequest 
type DescribeZoneAcceleratorConfigInfosRequest struct {
    *common.BaseRequest

    // ZoneId 要查询的可用区ID。
    // 例如：na-us-la-2a。
    // 不传时返回所有可用区的加速卡规格。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 要查询的加速卡规格ID。
    // 例如：z2a.v.T1U.c16m64.1。
    // 不传时返回所有规格。
    InstanceType *string `json:"instanceType,omitempty"`

}

type DescribeZoneAcceleratorConfigInfosResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeZoneAcceleratorConfigInfosResponseParams `json:"response,omitempty"`

}

// DescribeZoneAcceleratorConfigInfosResponseParams 
type DescribeZoneAcceleratorConfigInfosResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InstanceTypeQuotaSet 加速卡规格售卖信息列表。
    InstanceTypeQuotaSet []*AcceleratorTypeQuotaItem `json:"instanceTypeQuotaSet,omitempty"`

}

// AcceleratorTypeQuotaItem 描述加速卡规格在某可用区的售卖信息。
type AcceleratorTypeQuotaItem struct {

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // InstanceType 加速卡规格ID。
    // 例如：z2a.v.T1U.c16m64.1。
    // 创建实例时将此值传入 **CreateZecInstances** 的instanceType参数。
    InstanceType *string `json:"instanceType,omitempty"`

    // AcceleratorType 加速卡类型。
    // 取值范围：VPU。
    // 未来可能扩展TPU/NPU/LPU等。
    AcceleratorType *string `json:"acceleratorType,omitempty"`

    // CpuCount CPU核数。
    // 单位：核。
    CpuCount *int `json:"cpuCount,omitempty"`

    // Memory 内存容量。
    // 单位：GiB。
    Memory *int `json:"memory,omitempty"`

    // AcceleratorAmount 加速卡卡数。
    AcceleratorAmount *int `json:"acceleratorAmount,omitempty"`

    // InstanceTypeName 加速卡规格描述。
    InstanceTypeName *string `json:"instanceTypeName,omitempty"`

    // Bps 单张网卡的带宽上限。
    // 单位：比特/秒。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 单张网卡的收发包上限。
    // 单位：个/秒。
    Pps *int64 `json:"pps,omitempty"`

    // InventoryCapacity 加速卡系列库存档位，表示该加速卡系列在对应可用区所在区域的库存量级：`LIMITED`（小于1000）、`NORMAL`（1000–2000）、`SUFFICIENT`（2000–5000）、`ABUNDANT`（不小于5000）。
    // 加速卡实例数量远低于上述阈值，实际可用时通常为`LIMITED`。
    InventoryCapacity *string `json:"inventoryCapacity,omitempty"`

    // Price 该规格的价格。
    Price *PriceItem `json:"price,omitempty"`

}

// DescribeImagesRequest 
type DescribeImagesRequest struct {
    *common.BaseRequest

    // ZoneId 查询镜像所在的可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // ImageIds 镜像ID列表。
    ImageIds []string `json:"imageIds,omitempty"`

    // ImageName 根据镜像名称过滤。
    // 该字段支持模糊搜索。
    ImageName *string `json:"imageName,omitempty"`

    // Category 镜像所属分类。
    Category *string `json:"category,omitempty"`

    // ImageType 镜像类型。
    ImageType *string `json:"imageType,omitempty"`

    // ImageSource 镜像来源。
    ImageSource *string `json:"imageSource,omitempty"`

    // OsType 操作系统类型。
    OsType *string `json:"osType,omitempty"`

    // ImageStatus 镜像的状态。
    ImageStatus *string `json:"imageStatus,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeImagesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeImagesResponseParams `json:"response,omitempty"`

}

// DescribeImagesResponseParams 
type DescribeImagesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 镜像列表数据。
    DataSet []*Image `json:"dataSet,omitempty"`

}

// Image 描述镜像的基本信息。
type Image struct {

    // ImageId 镜像ID。
    ImageId *string `json:"imageId,omitempty"`

    // ImageName 镜像的名称。
    ImageName *string `json:"imageName,omitempty"`

    // ImageType 镜像的类型。
    ImageType *string `json:"imageType,omitempty"`

    // ImageSource 镜像的来源。
    ImageSource *string `json:"imageSource,omitempty"`

    // ImageSize 镜像的大小，单位GiB。
    // 当镜像为自定义镜像时此字段可能为null，当镜像状态处于`AVAILABLE`后有值。
    ImageSize *string `json:"imageSize,omitempty"`

    // MinDiskSize 创建实例系统盘所需最小容量，单位GiB。
    MinDiskSize *int `json:"minDiskSize,omitempty"`

    // ImageDescription 镜像描述信息。
    ImageDescription *string `json:"imageDescription,omitempty"`

    // ImageVersion 镜像的版本。
    ImageVersion *string `json:"imageVersion,omitempty"`

    // ImageStatus 镜像的状态。
    ImageStatus *string `json:"imageStatus,omitempty"`

    // NicNetworkType 镜像支持的网卡类型。
    NicNetworkType []string `json:"nicNetworkType,omitempty"`

    // Category 镜像的分类。
    Category *string `json:"category,omitempty"`

    // OsType 操作系统类型。
    OsType *string `json:"osType,omitempty"`

    // Tags 实例关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// CreateImageRequest 
type CreateImageRequest struct {
    *common.BaseRequest

    // InstanceId 需要制作镜像的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // ImageName 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    ImageName *string `json:"imageName,omitempty"`

    // ResourceGroupId 镜像所放的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建镜像时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateImageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateImageResponseParams `json:"response,omitempty"`

}

// CreateImageResponseParams 
type CreateImageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ImageId 镜像ID。
    ImageId *string `json:"imageId,omitempty"`

    // ImageName 镜像名称。
    ImageName *string `json:"imageName,omitempty"`

}

// DescribeCustomImagesRequest 
type DescribeCustomImagesRequest struct {
    *common.BaseRequest

    // RegionId 区域ID，传入时仅返回该区域可用的自定义镜像。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // ImageIds 镜像ID列表。
    // 可通过调用 **DescribeImages** 获取。
    ImageIds []string `json:"imageIds,omitempty"`

    // ImageName 根据镜像名称过滤。
    // 该字段支持模糊搜索。
    ImageName *string `json:"imageName,omitempty"`

    // Category 镜像所属分类。
    Category *string `json:"category,omitempty"`

    // OsType 操作系统类型。
    OsType *string `json:"osType,omitempty"`

    // ImageStatus 镜像的状态。
    ImageStatus *string `json:"imageStatus,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeCustomImagesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCustomImagesResponseParams `json:"response,omitempty"`

}

// DescribeCustomImagesResponseParams 
type DescribeCustomImagesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 镜像列表数据。
    DataSet []*CustomImage `json:"dataSet,omitempty"`

}

// CustomImage 描述自定义镜像的基本信息。
type CustomImage struct {

    // RegionIdList 镜像当前可用的区域ID列表。
    // 为空则说明镜像还处于创建中暂无任何区域可用。
    RegionIdList []string `json:"regionIdList,omitempty"`

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // ImageId 镜像ID。
    ImageId *string `json:"imageId,omitempty"`

    // ImageName 镜像的名称。
    ImageName *string `json:"imageName,omitempty"`

    // ImageType 镜像的类型。
    ImageType *string `json:"imageType,omitempty"`

    // ImageSource 镜像的来源。
    ImageSource *string `json:"imageSource,omitempty"`

    // ImageSize 镜像的大小，单位GiB。
    // 当镜像为自定义镜像时此字段可能为null，当镜像状态处于`AVAILABLE`后有值。
    ImageSize *string `json:"imageSize,omitempty"`

    // MinDiskSize 创建实例系统盘所需最小容量，单位GiB。
    MinDiskSize *int `json:"minDiskSize,omitempty"`

    // ImageDescription 镜像描述信息。
    ImageDescription *string `json:"imageDescription,omitempty"`

    // ImageVersion 镜像的版本。
    ImageVersion *string `json:"imageVersion,omitempty"`

    // ImageStatus 镜像的状态。
    ImageStatus *string `json:"imageStatus,omitempty"`

    // NicNetworkType 镜像支持的网卡类型。
    NicNetworkType []string `json:"nicNetworkType,omitempty"`

    // Category 镜像的分类。
    Category *string `json:"category,omitempty"`

    // OsType 操作系统类型。
    OsType *string `json:"osType,omitempty"`

    // Tags 实例关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// ModifyImagesAttributesRequest 
type ModifyImagesAttributesRequest struct {
    *common.BaseRequest

    // ImageIds 待修改属性的镜像ID列表。
    // 可通过调用 **DescribeImages** 获取。
    ImageIds []string `json:"imageIds,omitempty"`

    // ImageName 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    ImageName *string `json:"imageName,omitempty"`

}

type ModifyImagesAttributesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteImagesRequest 
type DeleteImagesRequest struct {
    *common.BaseRequest

    // ImageIds 镜像ID列表。
    // 可通过调用 **DescribeImages** 获取。
    ImageIds []string `json:"imageIds,omitempty"`

}

type DeleteImagesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteImagesResponseParams `json:"response,omitempty"`

}

// DeleteImagesResponseParams 
type DeleteImagesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ImageIds 操作失败的镜像ID列表。
    ImageIds []string `json:"imageIds,omitempty"`

}

// CopyImageRequest 
type CopyImageRequest struct {
    *common.BaseRequest

    // ImageId 自定义镜像ID。
    // 可通过调用 **DescribeImages** 获取。
    ImageId *string `json:"imageId,omitempty"`

    // RegionIdList 目标区域ID列表。
    RegionIdList []string `json:"regionIdList,omitempty"`

}

type CopyImageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteImageCopyRequest 
type DeleteImageCopyRequest struct {
    *common.BaseRequest

    // ImageId 自定义镜像ID。
    // 可通过调用 **DescribeImages** 获取。
    ImageId *string `json:"imageId,omitempty"`

    // RegionIds 待删除副本的区域ID列表。
    // 可通过调用 **DescribeRegions** 获取。
    RegionIds []string `json:"regionIds,omitempty"`

}

type DeleteImageCopyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeImageCopyProgressRequest 
type DescribeImageCopyProgressRequest struct {
    *common.BaseRequest

    // ImageId 自定义镜像ID。
    // 可通过调用 **DescribeImages** 获取。
    ImageId *string `json:"imageId,omitempty"`

}

type DescribeImageCopyProgressResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeImageCopyProgressResponseParams `json:"response,omitempty"`

}

// DescribeImageCopyProgressResponseParams 
type DescribeImageCopyProgressResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataSet 镜像复制进度列表，仅包含进行中的目标区域。
    // 镜像状态非SYNCING时返回空列表。
    DataSet []*ImageCopyProgress `json:"dataSet,omitempty"`

}

// ImageCopyProgress 描述自定义镜像在单个目标区域的复制进度。
type ImageCopyProgress struct {

    // DestRegionId 目标区域ID。
    DestRegionId *string `json:"destRegionId,omitempty"`

    // DestRegionName 目标区域名称。
    DestRegionName *string `json:"destRegionName,omitempty"`

    // SyncStage 复制阶段。
    SyncStage *string `json:"syncStage,omitempty"`

    // Queued 是否处于排队等待中，传输任务正在等待系统调度执行。
    Queued *bool `json:"queued,omitempty"`

    // SyncPercent 复制进度百分比，保留2位小数（如74.23）。
    SyncPercent *float64 `json:"syncPercent,omitempty"`

    // ErrorInfo 该目标区域复制异常或失败时返回的错误信息。
    ErrorInfo *string `json:"errorInfo,omitempty"`

}

// ImportImageRequest 
type ImportImageRequest struct {
    *common.BaseRequest

    // SourceUrl 镜像文件的下载链接，需为公开可访问的第三方存储链接。
    SourceUrl *string `json:"sourceUrl,omitempty"`

    // ImageName 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    ImageName *string `json:"imageName,omitempty"`

    // RegionId 镜像导入成功后分发到的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // OsDistro 镜像的操作系统，例如 Ubuntu、CentOS、Other Linux。
    // 仅用于控制台展示镜像名称，不影响导入。
    OsDistro *string `json:"osDistro,omitempty"`

    // ResourceGroupId 镜像所放的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 导入镜像时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type ImportImageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ImportImageResponseParams `json:"response,omitempty"`

}

// ImportImageResponseParams 
type ImportImageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ImageId 镜像ID。
    ImageId *string `json:"imageId,omitempty"`

}

type DescribeDiskRegionsRequest struct {
    *common.BaseRequest

}

type DescribeDiskRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDiskRegionsResponseParams `json:"response,omitempty"`

}

// DescribeDiskRegionsResponseParams 
type DescribeDiskRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 支持售卖云硬盘的节点ID列表。
    RegionIds []string `json:"regionIds,omitempty"`

}

// DescribeDiskCategoryRequest 
type DescribeDiskCategoryRequest struct {
    *common.BaseRequest

    // ZoneId 根据可用区ID筛选。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // DiskCategory 根据云硬盘种类筛选。
    // Basic NVMe SSD: 经济型NVMe SSD。
    // Standard NVMe SSD: 标准型NVMe SSD。
    // 默认为Standard NVMe SSD。
    DiskCategory *string `json:"diskCategory,omitempty"`

}

type DescribeDiskCategoryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDiskCategoryResponseParams `json:"response,omitempty"`

}

// DescribeDiskCategoryResponseParams 
type DescribeDiskCategoryResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CategoryZoneSet 可用区支持的云盘类型。
    CategoryZoneSet []*DescribeDiskCategoryItem `json:"categoryZoneSet,omitempty"`

}

// DescribeDiskCategoryItem 描述可用区支持的云盘类型的信息。
type DescribeDiskCategoryItem struct {

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // CategorySet 支持的云硬盘类型。
    CategorySet []string `json:"categorySet,omitempty"`

}

// InquiryPriceCreateDisksRequest 
type InquiryPriceCreateDisksRequest struct {
    *common.BaseRequest

    // ZoneId 可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // DiskSize 云硬盘大小。
    // 单位：GiB。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskAmount 云硬盘数量。
    DiskAmount *int `json:"diskAmount,omitempty"`

    // DiskCategory 云硬盘种类。
    // Basic NVMe SSD: 经济型NVMe SSD。
    // Standard NVMe SSD: 标准型NVMe SSD。
    DiskCategory *string `json:"diskCategory,omitempty"`

}

type InquiryPriceCreateDisksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateDisksResponseParams `json:"response,omitempty"`

}

// InquiryPriceCreateDisksResponseParams 
type InquiryPriceCreateDisksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataDiskPrice 云硬盘的价格。
    DataDiskPrice *PriceItem `json:"dataDiskPrice,omitempty"`

}

// DescribeDisksRequest 
type DescribeDisksRequest struct {
    *common.BaseRequest

    // DiskIds 根据云盘ID列表筛选。
    DiskIds []string `json:"diskIds,omitempty"`

    // DiskName 根据云盘名称筛选，该字段支持模糊搜索。
    DiskName *string `json:"diskName,omitempty"`

    // DiskStatus 根据云盘的状态进行筛选。
    DiskStatus *string `json:"diskStatus,omitempty"`

    // DiskType 根据云盘的类型进行筛选。
    DiskType *string `json:"diskType,omitempty"`

    // DiskCategory 根据云盘的分类进行筛选。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // InstanceId 根据云盘挂载的实例ID进行筛选。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // ZoneId 根据云盘所在的可用区进行筛选。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // RegionId 根据云盘所在的节点ID进行筛选。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // SnapshotAbility 根据云盘是否有快照能力进行筛选。
    SnapshotAbility *bool `json:"snapshotAbility,omitempty"`

    // ResourceGroupId 根据快照所属的资源组进行筛选。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeDisksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDisksResponseParams `json:"response,omitempty"`

}

// DescribeDisksResponseParams 
type DescribeDisksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int64 `json:"totalCount,omitempty"`

    // DataSet 云盘的结果集。
    DataSet []*DiskInfo `json:"dataSet,omitempty"`

}

// DiskInfo 描述云盘的基本信息。
type DiskInfo struct {

    // DiskId 云盘的ID。
    DiskId *string `json:"diskId,omitempty"`

    // DiskName 云盘的名称。
    DiskName *string `json:"diskName,omitempty"`

    // RegionId 云盘所在的节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // ZoneId 云盘所在节点的可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // DiskType 云盘的类型。
    DiskType *string `json:"diskType,omitempty"`

    // Portable 是否可卸载。
    Portable *bool `json:"portable,omitempty"`

    // DiskCategory 云盘的类别。
    // 本地盘（`diskType`为`LOCAL`）不返回该字段，种类见`localDiskCategory`。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // LocalDiskCategory 本地盘种类。
    // 仅本地盘（`diskType`为`LOCAL`）返回。
    LocalDiskCategory *string `json:"localDiskCategory,omitempty"`

    // HostFailurePolicy 本地盘的灾难处理策略。
    // 仅本地盘（`diskType`为`LOCAL`）返回。
    HostFailurePolicy *string `json:"hostFailurePolicy,omitempty"`

    // DiskSize 云盘的大小。
    // 单位：GiB。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskStatus 云盘的状态。
    DiskStatus *string `json:"diskStatus,omitempty"`

    // InstanceId 云盘绑定实例的ID。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceName 云盘绑定实例的名称。
    InstanceName *string `json:"instanceName,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime 到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // Period 周期。
    Period *int `json:"period,omitempty"`

    // ResourceGroupId 云盘所属的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 云盘所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Serial 云盘序号。
    // 可能为null，表示取不到值。
    Serial *string `json:"serial,omitempty"`

    // SnapshotAbility 是否具体快照能力。
    SnapshotAbility *bool `json:"snapshotAbility,omitempty"`

    // AutoSnapshotPolicyId 云盘关联的自动快照策略ID。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

    // Tags 该云盘关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // BurstingEnabled 是否开启Burst。
    BurstingEnabled *bool `json:"burstingEnabled,omitempty"`

}

// CreateDisksRequest 
type CreateDisksRequest struct {
    *common.BaseRequest

    // InstanceChargePostpaid 后付费云硬盘的承诺周期。
    // 仅在需要指定承诺周期时传递。
    InstanceChargePostpaid *ChargePostpaid `json:"instanceChargePostpaid,omitempty"`

    // ZoneId 云硬盘所属的可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // DiskName 云盘名称。
    // 范围1到64个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    // 当不传`diskNames`时必填。
    DiskName *string `json:"diskName,omitempty"`

    // DiskNames 每块云硬盘各自的名称。
    // 数量需要与`diskAmount`字段一致，命名规则同`diskName`。
    // 不传则本批次云硬盘均使用`diskName`命名。
    DiskNames []string `json:"diskNames,omitempty"`

    // DiskSize 云硬盘大小，单位GiB。
    DiskSize *int `json:"diskSize,omitempty"`

    // DiskAmount 需要创建的云硬盘的数量。
    DiskAmount *int `json:"diskAmount,omitempty"`

    // InstanceId 云硬盘挂载的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceIds 要绑定的实例ID。
    // 数量需要与`diskAmount`字段一致，每个云硬盘各绑定一个不同实例；与`instanceId`同时传递时以`instanceId`为准。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // ResourceGroupId 云硬盘所在的资源组ID。
    // 如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // DiskCategory 云硬盘种类。
    // Basic NVMe SSD/BASIC_NVME_SSD: 经济型NVMe SSD。
    // Standard NVMe SSD/NVME_SSD: 标准型NVMe SSD。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // SnapshotId 使用快照ID进行创建。
    // 如果传入则根据此快照创建云硬盘，快照的云盘类型必须为数据盘快照。
    // 可通过调用 **DescribeSnapshots** 获取。
    SnapshotId *string `json:"snapshotId,omitempty"`

    // MarketingOptions 市场营销的相关选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建云硬盘时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // BurstingEnabled 是否开启性能突发。
    BurstingEnabled *bool `json:"burstingEnabled,omitempty"`

}

// ChargePostpaid 后付费模式，即按量付费相关参数设置。
type ChargePostpaid struct {

    // Period 后付费时长。
    // 单位：月。
    Period *int `json:"period,omitempty"`

}

type CreateDisksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateDisksResponseParams `json:"response,omitempty"`

}

// CreateDisksResponseParams 
type CreateDisksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DiskIds 创建的云硬盘ID列表。
    DiskIds []string `json:"diskIds,omitempty"`

    // OrderNumber 本次创建对应的订单编号。
    OrderNumber *string `json:"orderNumber,omitempty"`

}

// AttachDisksRequest 
type AttachDisksRequest struct {
    *common.BaseRequest

    // DiskIds 需要挂载的云硬盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

    // InstanceId 被挂载的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type AttachDisksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AttachDisksResponseParams `json:"response,omitempty"`

}

// AttachDisksResponseParams 
type AttachDisksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedDiskIds 挂载失败的云硬盘。
    FailedDiskIds []string `json:"failedDiskIds,omitempty"`

}

// DetachDisksRequest 
type DetachDisksRequest struct {
    *common.BaseRequest

    // DiskIds 要卸载的云盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

    // InstanceCheckFlag 是否检测实例的运行状态。
    // 开启时，云硬盘所挂载的实例必须已关机才允许卸载；关闭时，不检测实例状态。
    InstanceCheckFlag *bool `json:"instanceCheckFlag,omitempty"`

}

type DetachDisksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DetachDisksResponseParams `json:"response,omitempty"`

}

// DetachDisksResponseParams 
type DetachDisksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedDiskIds 解绑失败的云硬盘。
    FailedDiskIds []string `json:"failedDiskIds,omitempty"`

}

// ModifyDisksAttributesRequest 
type ModifyDisksAttributesRequest struct {
    *common.BaseRequest

    // DiskIds 需要修改的云盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

    // DiskName 云盘名称。
    // 范围1到64个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    DiskName *string `json:"diskName,omitempty"`

}

type ModifyDisksAttributesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ResizeDiskRequest 
type ResizeDiskRequest struct {
    *common.BaseRequest

    // DiskId 云硬盘ID。
    // 通过 **DescribeDisks** 接口查询。
    DiskId *string `json:"diskId,omitempty"`

    // DiskSize 云硬盘扩容后的大小。
    // 单位GiB。
    // 必须大于当前云硬盘大小，不支持缩容。
    DiskSize *int `json:"diskSize,omitempty"`

}

type ResizeDiskResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ReleaseDiskRequest 
type ReleaseDiskRequest struct {
    *common.BaseRequest

    // DiskId 要删除的云硬盘ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

}

type ReleaseDiskResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewDiskRequest 
type RenewDiskRequest struct {
    *common.BaseRequest

    // DiskId 要恢复的云硬盘ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

}

type RenewDiskResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyDisksResourceGroupRequest 
type ModifyDisksResourceGroupRequest struct {
    *common.BaseRequest

    // DiskIds 要迁移资源组的云盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

    // ResourceGroupId 目标资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type ModifyDisksResourceGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeDiskMonitorDataRequest 
type DescribeDiskMonitorDataRequest struct {
    *common.BaseRequest

    // DiskId 云硬盘唯一标识ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

    // MetricType 云硬盘监控指标类型。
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

type DescribeDiskMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDiskMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeDiskMonitorDataResponseParams 
type DescribeDiskMonitorDataResponseParams struct {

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

// InquiryPriceResizeDiskRequest 
type InquiryPriceResizeDiskRequest struct {
    *common.BaseRequest

    // DiskId 云硬盘ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

    // DiskSize 云硬盘扩容后的目标大小。
    // 单位：GiB。
    // 不能小于当前云硬盘大小。
    DiskSize *int `json:"diskSize,omitempty"`

}

type InquiryPriceResizeDiskResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceResizeDiskResponseParams `json:"response,omitempty"`

}

// InquiryPriceResizeDiskResponseParams 
type InquiryPriceResizeDiskResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DiskPrice 扩容后云硬盘的价格。
    DiskPrice *PriceItem `json:"diskPrice,omitempty"`

    // SpecPrice 系统盘扩容时，对应实例的规格价格。
    // 仅当云硬盘为系统盘且实例类型为VM时返回。
    SpecPrice *PriceItem `json:"specPrice,omitempty"`

    // GpuPrice 系统盘扩容时，对应实例的GPU价格。
    // 仅当云硬盘为系统盘且实例类型为GPU时返回。
    GpuPrice *PriceItem `json:"gpuPrice,omitempty"`

    // AcceleratorPrice 系统盘扩容时，对应实例的加速卡价格。
    // 仅当云硬盘为系统盘且实例类型为加速卡时返回。
    AcceleratorPrice *PriceItem `json:"acceleratorPrice,omitempty"`

    // DiskPerf 扩容后云硬盘的性能配置信息。
    DiskPerf *DiskPerfItem `json:"diskPerf,omitempty"`

    // PreviousPrices 扩容前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *ResizeDiskPreviousPrices `json:"previousPrices,omitempty"`

}

// DiskPerfItem 云硬盘性能信息。
type DiskPerfItem struct {

    // MaxIops 未开启突发时的最大IOPS。
    MaxIops *int `json:"maxIops,omitempty"`

    // MaxBandwidth 未开启突发时的最大带宽，单位：MB/s。
    MaxBandwidth *int `json:"maxBandwidth,omitempty"`

    // IopsBurst 开启突发后的IOPS。
    IopsBurst *int `json:"iopsBurst,omitempty"`

    // BandwidthBurst 开启突发后的带宽，单位：MB/s。
    BandwidthBurst *int `json:"bandwidthBurst,omitempty"`

}

// ResizeDiskPreviousPrices 扩容前各计费项当前生效的价格。
type ResizeDiskPreviousPrices struct {

    // DiskPrice 扩容前云硬盘的价格。
    DiskPrice *PriceItem `json:"diskPrice,omitempty"`

    // SpecPrice 扩容前对应实例的规格价格。
    // 仅系统盘扩容且实例类型为VM时返回。
    SpecPrice *PriceItem `json:"specPrice,omitempty"`

    // GpuPrice 扩容前对应实例的GPU价格。
    // 仅系统盘扩容且实例类型为GPU时返回。
    GpuPrice *PriceItem `json:"gpuPrice,omitempty"`

    // AcceleratorPrice 扩容前对应实例的加速卡价格。
    // 仅系统盘扩容且实例类型为加速卡时返回。
    AcceleratorPrice *PriceItem `json:"acceleratorPrice,omitempty"`

}

// DescribeLocalDiskSpecsRequest 
type DescribeLocalDiskSpecsRequest struct {
    *common.BaseRequest

    // ZoneId 可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

}

type DescribeLocalDiskSpecsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeLocalDiskSpecsResponseParams `json:"response,omitempty"`

}

// DescribeLocalDiskSpecsResponseParams 
type DescribeLocalDiskSpecsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // LocalDiskSpecs 可用区可售的本地盘规格列表。
    // 返回空列表表示该可用区不售卖本地盘。
    LocalDiskSpecs []*LocalDiskSpec `json:"localDiskSpecs,omitempty"`

}

// LocalDiskSpec 描述了一种可售的本地盘规格。
type LocalDiskSpec struct {

    // DiskCategory 本地盘种类。
    // 创建实例或询价时作为`localDisks.diskCategory`传入。
    DiskCategory *string `json:"diskCategory,omitempty"`

    // DiskSize 本地盘大小。
    // 单位：GiB。
    // 本地盘只能按固定容量档位购买，创建实例或询价时作为`localDisks.diskSize`传入。
    DiskSize *int `json:"diskSize,omitempty"`

    // InstanceTypes 可配置该规格本地盘的实例类型族列表，如`z2a`。
    // 只有实例规格（如`z2a.cpu.1`）的第一段（实例类型族）在列表中的实例才能配置该规格。
    InstanceTypes []string `json:"instanceTypes,omitempty"`

}

// DescribeSnapshotsRequest 
type DescribeSnapshotsRequest struct {
    *common.BaseRequest

    // SnapshotIds 根据快照ID列表进行过滤。
    SnapshotIds []string `json:"snapshotIds,omitempty"`

    // ZoneId 快照所属的可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // Status 根据快照的状态过滤。
    Status *string `json:"status,omitempty"`

    // DiskIds 按照快照所属的云硬盘ID过滤。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

    // DiskType 根据快照的云盘类型过滤。
    DiskType *string `json:"diskType,omitempty"`

    // SnapshotType 根据快照类型过滤。
    SnapshotType *string `json:"snapshotType,omitempty"`

    // SnapshotName 根据快照显示名称过滤。
    // 该字段支持模糊搜索。
    SnapshotName *string `json:"snapshotName,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type DescribeSnapshotsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeSnapshotsResponseParams `json:"response,omitempty"`

}

// DescribeSnapshotsResponseParams 
type DescribeSnapshotsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的快照总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的快照列表数据。
    DataSet []*SnapshotInfo `json:"dataSet,omitempty"`

}

// SnapshotInfo 描述快照的信息。
type SnapshotInfo struct {

    // SnapshotId 快照唯一ID。
    SnapshotId *string `json:"snapshotId,omitempty"`

    // SnapshotName 快照显示名称。
    SnapshotName *string `json:"snapshotName,omitempty"`

    // ZoneId 快照所属的可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // Status 快照的状态。
    Status *string `json:"status,omitempty"`

    // SnapshotType 快照的类型。
    SnapshotType *string `json:"snapshotType,omitempty"`

    // RetentionTime 快照的保留到期时间。
    // 如果取不到值，说明快照为永久保留。
    RetentionTime *string `json:"retentionTime,omitempty"`

    // DiskId 云盘ID。
    DiskId *string `json:"diskId,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // DiskAbility 是否具备创建disk的能力。
    DiskAbility *bool `json:"diskAbility,omitempty"`

    // ResourceGroup 所属的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

}

// CreateSnapshotRequest 
type CreateSnapshotRequest struct {
    *common.BaseRequest

    // DiskId 云硬盘ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

    // SnapshotName 快照名称。
    SnapshotName *string `json:"snapshotName,omitempty"`

    // RetentionTime 保留的到期时间。
    // 格式为：yyyy-MM-ddTHH:mm:ssZ。
    // 如果不传，则代表永久保留。
    // 指定时间必须在当前时间24小时后。
    RetentionTime *string `json:"retentionTime,omitempty"`

}

type CreateSnapshotResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateSnapshotResponseParams `json:"response,omitempty"`

}

// CreateSnapshotResponseParams 
type CreateSnapshotResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SnapshotId 创建的快照ID。
    SnapshotId *string `json:"snapshotId,omitempty"`

}

// ModifySnapshotsAttributeRequest 
type ModifySnapshotsAttributeRequest struct {
    *common.BaseRequest

    // SnapshotIds 快照ID列表。
    // 可通过调用 **DescribeSnapshots** 获取。
    SnapshotIds []string `json:"snapshotIds,omitempty"`

    // SnapshotName 快照名称。
    SnapshotName *string `json:"snapshotName,omitempty"`

    // RetentionTime 快照过期时间。
    // 格式为：yyyy-MM-ddTHH:mm:ssZ。
    // 需要永久保留时，请设置`isPermanent`=`true`。
    // 指定该时间时，必须晚于当前时间24小时。
    RetentionTime *string `json:"retentionTime,omitempty"`

    // IsPermanent 该定期快照策略创建的快照是否永久保留。
    IsPermanent *bool `json:"isPermanent,omitempty"`

}

type ModifySnapshotsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ApplySnapshotRequest 
type ApplySnapshotRequest struct {
    *common.BaseRequest

    // SnapshotId 快照唯一ID。
    // 可通过调用 **DescribeSnapshots** 获取。
    SnapshotId *string `json:"snapshotId,omitempty"`

    // DiskId 云硬盘ID。
    // 可通过调用 **DescribeDisks** 获取。
    DiskId *string `json:"diskId,omitempty"`

}

type ApplySnapshotResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteSnapshotsRequest 
type DeleteSnapshotsRequest struct {
    *common.BaseRequest

    // SnapshotIds 快照ID列表。
    // 可通过调用 **DescribeSnapshots** 获取。
    SnapshotIds []string `json:"snapshotIds,omitempty"`

}

type DeleteSnapshotsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteSnapshotsResponseParams `json:"response,omitempty"`

}

// DeleteSnapshotsResponseParams 
type DeleteSnapshotsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SnapshotIds 操作失败的快照ID。
    SnapshotIds []string `json:"snapshotIds,omitempty"`

}

// CreateAutoSnapshotPolicyRequest 
type CreateAutoSnapshotPolicyRequest struct {
    *common.BaseRequest

    // ZoneId 可用区ID。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // AutoSnapshotPolicyName 自动快照策略的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    AutoSnapshotPolicyName *string `json:"autoSnapshotPolicyName,omitempty"`

    // RepeatWeekDays 自动快照的重复日期。
    // 单位为天，周期为星期，例如1表示周一。
    RepeatWeekDays []int `json:"repeatWeekDays,omitempty"`

    // Hours 指定定期快照策略的触发时间。
    // 使用UTC时间，单位为小时。
    // 00:00 ~ 23:00共24个时间点可选，1表示01:00，依此类推。
    Hours []int `json:"hours,omitempty"`

    // RetentionDays 自动快照的保留时间，单位为天。
    // 如果设置为-1，则代表永久保留。
    // 默认为永久保存。
    // 取值范围：-1或[1,65535]。
    RetentionDays *int `json:"retentionDays,omitempty"`

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建自动快照时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateAutoSnapshotPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateAutoSnapshotPolicyResponseParams `json:"response,omitempty"`

}

// CreateAutoSnapshotPolicyResponseParams 
type CreateAutoSnapshotPolicyResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // AutoSnapshotPolicyId 自动快照策略的ID。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

}

// DescribeAutoSnapshotPoliciesRequest 
type DescribeAutoSnapshotPoliciesRequest struct {
    *common.BaseRequest

    // AutoSnapshotPolicyIds 根据自动快照策略的ID进行过滤。
    AutoSnapshotPolicyIds []string `json:"autoSnapshotPolicyIds,omitempty"`

    // ZoneIds 根据自动快照策略的可用区ID进行过滤。
    // 可通过调用 **DescribeZones** 获取。
    ZoneIds []string `json:"zoneIds,omitempty"`

    // AutoSnapshotPolicyName 根据自动快照策略的名称进行过滤。
    // 该字段支持模糊搜索。
    AutoSnapshotPolicyName *string `json:"autoSnapshotPolicyName,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeAutoSnapshotPoliciesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAutoSnapshotPoliciesResponseParams `json:"response,omitempty"`

}

// DescribeAutoSnapshotPoliciesResponseParams 
type DescribeAutoSnapshotPoliciesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataSet 查询的自动快照策略数据结果。
    DataSet []*AutoSnapshotPolicy `json:"dataSet,omitempty"`

    // TotalCount 符合匹配的总数量。
    TotalCount *int `json:"totalCount,omitempty"`

}

// AutoSnapshotPolicy 描述自动快照策略的相关信息。
type AutoSnapshotPolicy struct {

    // AutoSnapshotPolicyId 自动快照策略ID。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

    // ZoneId 可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // AutoSnapshotPolicyName 自动快照策略的名称。
    AutoSnapshotPolicyName *string `json:"autoSnapshotPolicyName,omitempty"`

    // RepeatWeekDays 自动快照的重复日期。
    // 单位为天，周期为星期，例如1表示周一。
    RepeatWeekDays []int `json:"repeatWeekDays,omitempty"`

    // Hours 指定定期快照策略的触发时间。
    // 使用UTC时间，单位为小时。
    // 00:00 ~ 23:00共24个时间点可选，1表示01:00，依此类推。
    Hours []int `json:"hours,omitempty"`

    // RetentionDays 自动快照的保留时间，单位为天。
    // 如果设置为-1，则代表永久保留。
    // 取值范围：-1或[1,65535]。
    RetentionDays *int `json:"retentionDays,omitempty"`

    // DiskNum 关联的云盘数量。
    DiskNum *int `json:"diskNum,omitempty"`

    // CreateTime 策略创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroup 资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // DiskIdSet 关联的云盘ID。
    DiskIdSet []string `json:"diskIdSet,omitempty"`

    // Tags 自动快照策略关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// ApplyAutoSnapshotPolicyRequest 
type ApplyAutoSnapshotPolicyRequest struct {
    *common.BaseRequest

    // AutoSnapshotPolicyId 自动快照策略ID。
    // 可通过调用 **DescribeAutoSnapshotPolicies** 获取。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

    // DiskIds 要添加的磁盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

}

type ApplyAutoSnapshotPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CancelAutoSnapshotPolicyRequest 
type CancelAutoSnapshotPolicyRequest struct {
    *common.BaseRequest

    // AutoSnapshotPolicyId 自动快照策略ID。
    // 可通过调用 **DescribeAutoSnapshotPolicies** 获取。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

    // DiskIds 要移除的磁盘ID列表。
    // 可通过调用 **DescribeDisks** 获取。
    DiskIds []string `json:"diskIds,omitempty"`

}

type CancelAutoSnapshotPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyAutoSnapshotPolicyRequest 
type ModifyAutoSnapshotPolicyRequest struct {
    *common.BaseRequest

    // AutoSnapshotPolicyId 自动快照策略的ID。
    // 可通过调用 **DescribeAutoSnapshotPolicies** 获取。
    AutoSnapshotPolicyId *string `json:"autoSnapshotPolicyId,omitempty"`

    // AutoSnapshotPolicyName 自动快照策略的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    AutoSnapshotPolicyName *string `json:"autoSnapshotPolicyName,omitempty"`

    // RepeatWeekDays 自动快照的重复日期。
    // 单位为天，周期为星期，例如1表示周一。
    RepeatWeekDays []int `json:"repeatWeekDays,omitempty"`

    // Hours 指定定期快照策略的触发时间。
    // 使用UTC时间，单位为小时。
    // 00:00 ~ 23:00共24个时间点可选，1表示01:00，依此类推。
    Hours []int `json:"hours,omitempty"`

    // RetentionDays 自动快照的保留时间，单位为天。
    // 如果设置为-1，则代表永久保留。
    // 取值范围：-1或[1,65535]。
    RetentionDays *int `json:"retentionDays,omitempty"`

}

type ModifyAutoSnapshotPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteAutoSnapshotPoliciesRequest 
type DeleteAutoSnapshotPoliciesRequest struct {
    *common.BaseRequest

    // AutoSnapshotPolicyIds 要删除的自动快照策略ID列表。
    // 可通过调用 **DescribeAutoSnapshotPolicies** 获取。
    AutoSnapshotPolicyIds []string `json:"autoSnapshotPolicyIds,omitempty"`

}

type DeleteAutoSnapshotPoliciesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DescribeNetworkInterfaceRegionsRequest struct {
    *common.BaseRequest

}

type DescribeNetworkInterfaceRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNetworkInterfaceRegionsResponseParams `json:"response,omitempty"`

}

// DescribeNetworkInterfaceRegionsResponseParams 
type DescribeNetworkInterfaceRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 支持网卡的节点ID。
    RegionIds []string `json:"regionIds,omitempty"`

}

// DescribeNetworkInterfacesRequest 
type DescribeNetworkInterfacesRequest struct {
    *common.BaseRequest

    // NicIds 根据网卡ID过滤。
    // 最多传入100个ID。
    NicIds []string `json:"nicIds,omitempty"`

    // Name 根据网卡所属的名称过滤。
    // 该字段支持模糊搜索。
    Name *string `json:"name,omitempty"`

    // RegionId 根据网卡所属的节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 根据网卡所属的VPC ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // SubnetId 根据网卡所属的子网ID过滤。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // InstanceId 网卡关联的实例ID过滤。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // Status 根据网卡的状态过滤。
    Status *string `json:"status,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // NicType 根据网卡的类型筛选过滤。
    NicType *string `json:"nicType,omitempty"`

    // ResourceGroupId 根据网卡所属的资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // SecurityGroupId 根据网卡所属的安全组ID过滤。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

    // NicSubnetType 根据网卡堆栈类型筛选。
    // 枚举值：IPv4 / IPv4_IPv6 / IPv6。
    // 配合subnetId使用可查出子网内持有IPv6的全部网卡。
    NicSubnetType *string `json:"nicSubnetType,omitempty"`

}

type DescribeNetworkInterfacesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNetworkInterfacesResponseParams `json:"response,omitempty"`

}

// DescribeNetworkInterfacesResponseParams 
type DescribeNetworkInterfacesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 网卡的结果集。
    DataSet []*NicInfo `json:"dataSet,omitempty"`

}

// ModifyNetworkInterfaceAttributeRequest 
type ModifyNetworkInterfaceAttributeRequest struct {
    *common.BaseRequest

    // NicId 需要修改的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // Name 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // SecurityGroupId 修改网卡绑定的目标安全组ID。
    // 目前一张网卡只能关联一个安全组。
    // 指定该字段会解绑网卡原来的安全组。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type ModifyNetworkInterfaceAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyNetworkInterfacesAttributeRequest 
type ModifyNetworkInterfacesAttributeRequest struct {
    *common.BaseRequest

    // NicIds 需要修改的网卡ID列表。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicIds []string `json:"nicIds,omitempty"`

    // Name 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifyNetworkInterfacesAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateNetworkInterfaceRequest 
type CreateNetworkInterfaceRequest struct {
    *common.BaseRequest

    // Name 网卡名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // SubnetId 子网的ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // NicStackType 网卡的IP堆栈类型。
    // 如果不指定，会根据子网堆栈类型决定：子网为IPv4时网卡为IPv4，子网为IPv6时网卡为IPv6。
    // 需要双栈网卡时，请显式指定该参数。
    NicStackType *string `json:"nicStackType,omitempty"`

    // ResourceGroupId 网卡创建所在的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // SecurityGroupId 指定安全组ID。
    // 目前一个网卡只能关联1个安全组。
    // 如果未指定，会默认用VPC关联下的安全组。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // InternetChargeType 公网IPv6的网络计费方式。
    // 当子网的堆栈类型包括V6且为公网时，需要指定。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 公网IPv6的带宽限速。
    // 单位Mbps。
    // 当子网的堆栈类型包括V6且为公网时，需要指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // PackageSize 公网IPv6的流量包大小。
    // 单位为TB。
    // 值要求为0或0.1的倍数。
    // 当子网堆栈类型包含IPv6且为公网，且网络计费方式为流量计费（`ByTrafficPackage`）时，需要指定该参数。
    PackageSize *float64 `json:"packageSize,omitempty"`

    // ClusterId 公网IPv6所指定的共享带宽包ID。
    // 当子网堆栈类型包含IPv6且为公网，且网络计费方式为共享带宽包计费（`BandwidthCluster`）时，需要指定该参数。
    ClusterId *string `json:"clusterId,omitempty"`

    // EipBindType 公网IP的绑定模式。
    // 当分配公网IP时需要指定。
    // 绑定网段(Block)型EIP时只能使用`Passthrough`，必须显式指定（不能省略，省略等价于`FullNat`会被拒绝）。
    EipBindType *string `json:"eipBindType,omitempty"`

    // EipIds 分配已有的EIP到网卡上。
    // IP数量必须和创建的网卡数量一致。
    // 请确保创建的网卡`ipStackType`包含`IPv4`。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // MarketingOptions 市场营销相关的选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建网卡时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateNetworkInterfaceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateNetworkInterfaceResponseParams `json:"response,omitempty"`

}

// CreateNetworkInterfaceResponseParams 
type CreateNetworkInterfaceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NicId 创建的辅助网卡ID。
    NicId *string `json:"nicId,omitempty"`

}

// DeleteNetworkInterfaceRequest 
type DeleteNetworkInterfaceRequest struct {
    *common.BaseRequest

    // NicId 要删除的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

}

type DeleteNetworkInterfaceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AttachNetworkInterfaceRequest 
type AttachNetworkInterfaceRequest struct {
    *common.BaseRequest

    // NicId 需要操作的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // InstanceId 需要绑定的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type AttachNetworkInterfaceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DetachNetworkInterfaceRequest 
type DetachNetworkInterfaceRequest struct {
    *common.BaseRequest

    // NicId 需要操作的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

}

type DetachNetworkInterfaceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssignNetworkInterfaceIpv4Request 
type AssignNetworkInterfaceIpv4Request struct {
    *common.BaseRequest

    // NicId 需要绑定的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // IpAddress 绑定的内网IP地址。
    // 该地址必须属于子网的CIDR内，且未被使用。
    IpAddress *string `json:"ipAddress,omitempty"`

}

type AssignNetworkInterfaceIpv4Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// BatchAssignNetworkInterfaceIpv4Request 
type BatchAssignNetworkInterfaceIpv4Request struct {
    *common.BaseRequest

    // NicId 要操作的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // IpAddresses 内网IP地址列表。
    // IP地址必须在网卡所属子网CIDR范围内，且不能是网关/广播/网络地址。
    IpAddresses []string `json:"ipAddresses,omitempty"`

    // IpAddressCount 指定额外绑定的内网IP数量。
    // 该字段与`ipAddresses`必须指定其一，如果都指定，则会以`ipAddresses`有效。
    IpAddressCount *int `json:"ipAddressCount,omitempty"`

}

type BatchAssignNetworkInterfaceIpv4Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *BatchAssignNetworkInterfaceIpv4ResponseParams `json:"response,omitempty"`

}

// BatchAssignNetworkInterfaceIpv4ResponseParams 
type BatchAssignNetworkInterfaceIpv4ResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // IpAddresses 绑定的内网IP地址。
    IpAddresses []string `json:"ipAddresses,omitempty"`

}

// UnassignNetworkInterfaceIpv4Request 
type UnassignNetworkInterfaceIpv4Request struct {
    *common.BaseRequest

    // NicId 网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // Deprecated: IpAddress 已废弃，请不要使用。
    // IpAddress 需要解绑的IPv4地址。
    // 该字段已过时，请使用`ipAddresses`，如果两者均指定，则以`ipAddresses`为准。
    IpAddress *string `json:"ipAddress,omitempty"`

    // IpAddresses 需要解绑的内网IPv4地址。
    IpAddresses []string `json:"ipAddresses,omitempty"`

}

type UnassignNetworkInterfaceIpv4Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeNetworkInterfaceMonitorDataRequest 
type DescribeNetworkInterfaceMonitorDataRequest struct {
    *common.BaseRequest

    // NicId 网卡唯一标识ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // MetricType 网卡监控指标类型。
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

type DescribeNetworkInterfaceMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNetworkInterfaceMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeNetworkInterfaceMonitorDataResponseParams 
type DescribeNetworkInterfaceMonitorDataResponseParams struct {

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

// ReplaceNetworkInterfacePrimaryIpv4Request 
type ReplaceNetworkInterfacePrimaryIpv4Request struct {
    *common.BaseRequest

    // NicId 需要变更的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // PrimaryIpAddress 变更的目标内网IPv4地址。
    // 该地址必须属于子网的CIDR内，且未被使用。
    // 如果未指定，将自动分配子网内当前可用的最小IP地址。
    PrimaryIpAddress *string `json:"primaryIpAddress,omitempty"`

    // RebootInstance 是否在变更成功后自动重启已绑定的运行中实例，使新的主内网IPv4地址在实例内立即生效。
    // 传false时不会自动重启，需自行重启实例后新IP才会生效。
    // 如果网卡未绑定实例、绑定的实例未处于运行中、或本次未产生实际变更（如指定了与当前相同的IP），则无论本参数取值如何都不会触发重启。
    RebootInstance *bool `json:"rebootInstance,omitempty"`

}

type ReplaceNetworkInterfacePrimaryIpv4Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ReplaceNetworkInterfacePrimaryIpv4ResponseParams `json:"response,omitempty"`

}

// ReplaceNetworkInterfacePrimaryIpv4ResponseParams 
type ReplaceNetworkInterfacePrimaryIpv4ResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NicId 网卡ID。
    NicId *string `json:"nicId,omitempty"`

    // PrimaryIpAddress 变更后生效的主内网IPv4地址。
    PrimaryIpAddress *string `json:"primaryIpAddress,omitempty"`

}

// CreateNetworkInterfacePermissionRequest 
type CreateNetworkInterfacePermissionRequest struct {
    *common.BaseRequest

    // NicId 要授权的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    // 不支持主网卡，网卡状态须为 `AVAILABLE`。
    NicId *string `json:"nicId,omitempty"`

    // GranteeCid 被授权账号的cid，不能是网卡所属账号。
    // 一张网卡只能授权给一个账号；对同一账号重复授权同一操作时，返回已有的授权。
    GranteeCid *string `json:"granteeCid,omitempty"`

    // Permission 授权的操作。
    Permission *string `json:"permission,omitempty"`

}

type CreateNetworkInterfacePermissionResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateNetworkInterfacePermissionResponseParams `json:"response,omitempty"`

}

// CreateNetworkInterfacePermissionResponseParams 
type CreateNetworkInterfacePermissionResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PermissionId 网卡授权ID。
    PermissionId *string `json:"permissionId,omitempty"`

}

// DescribeNetworkInterfacePermissionsRequest 
type DescribeNetworkInterfacePermissionsRequest struct {
    *common.BaseRequest

    // NicIds 根据网卡ID过滤。
    // 最多传入100个ID。
    NicIds []string `json:"nicIds,omitempty"`

    // PermissionIds 根据网卡授权ID过滤。
    // 最多传入100个ID。
    PermissionIds []string `json:"permissionIds,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeNetworkInterfacePermissionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNetworkInterfacePermissionsResponseParams `json:"response,omitempty"`

}

// DescribeNetworkInterfacePermissionsResponseParams 
type DescribeNetworkInterfacePermissionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 网卡授权的结果集。
    DataSet []*NetworkInterfacePermission `json:"dataSet,omitempty"`

}

// NetworkInterfacePermission 网卡授权信息。
type NetworkInterfacePermission struct {

    // PermissionId 网卡授权ID。
    PermissionId *string `json:"permissionId,omitempty"`

    // NicId 网卡ID。
    NicId *string `json:"nicId,omitempty"`

    // GranteeCid 被授权账号的cid。
    GranteeCid *string `json:"granteeCid,omitempty"`

    // Permission 授权的操作。
    Permission *string `json:"permission,omitempty"`

    // CreateTime 授权的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// DeleteNetworkInterfacePermissionRequest 
type DeleteNetworkInterfacePermissionRequest struct {
    *common.BaseRequest

    // PermissionId 要删除的网卡授权ID。
    // 可通过调用 **DescribeNetworkInterfacePermissions** 获取。
    PermissionId *string `json:"permissionId,omitempty"`

    // Force 被授权账号已把网卡绑定到它的实例时，是否仍然删除授权。
    // 为 `false` 时拒绝删除；删除授权不会解绑网卡。
    Force *bool `json:"force,omitempty"`

}

type DeleteNetworkInterfacePermissionResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribePoolsRequest 
type DescribePoolsRequest struct {
    *common.BaseRequest

    // PoolIds 根据公网IP池的ID。
    PoolIds []string `json:"poolIds,omitempty"`

    // RegionId 根据公网IP池的所在节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name 根据公网IP池的名称过滤。
    // 支持模糊查询。
    Name *string `json:"name,omitempty"`

    // PageSize 返回的分页大小，默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribePoolsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePoolsResponseParams `json:"response,omitempty"`

}

// DescribePoolsResponseParams 
type DescribePoolsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 公网IP池列表的结果数据。
    DataSet []*PoolInfo `json:"dataSet,omitempty"`

}

// PoolInfo 描述公网IP池的基本信息。
type PoolInfo struct {

    // PoolId 公网IP池的ID。
    PoolId *string `json:"poolId,omitempty"`

    // RegionId 公网IP池所在的节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Name 公网IP池的名称。
    Name *string `json:"name,omitempty"`

    // CreateTime 公网IP池的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // Ipv4CidrCount CIDR IPv4的数量。
    Ipv4CidrCount *int `json:"ipv4CidrCount,omitempty"`

    // Ipv6CidrCount CIDR IPv6的数量。
    Ipv6CidrCount *int `json:"ipv6CidrCount,omitempty"`

}

type DescribeCidrRegionsRequest struct {
    *common.BaseRequest

}

type DescribeCidrRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCidrRegionsResponseParams `json:"response,omitempty"`

}

// DescribeCidrRegionsResponseParams 
type DescribeCidrRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 支持售卖CIDR的节点ID。
    RegionIds []string `json:"regionIds,omitempty"`

}

// DescribeCidrPriceRequest 
type DescribeCidrPriceRequest struct {
    *common.BaseRequest

    // RegionId 查询CIDR所在的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 查询CIDR的IP线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType 查询CIDR的IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Netmask 需要查询的CIDR子网数量和掩码信息。
    Netmask *NetmaskInfo `json:"netmask,omitempty"`

}

// NetmaskInfo 描述CIDR掩码的信息。
type NetmaskInfo struct {

    // Netmask 掩码大小。
    Netmask *int `json:"netmask,omitempty"`

    // Amount CIDR的数量。
    Amount *int `json:"amount,omitempty"`

}

type DescribeCidrPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCidrPriceResponseParams `json:"response,omitempty"`

}

// DescribeCidrPriceResponseParams 
type DescribeCidrPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CidrPrice CIDR的价格信息。
    CidrPrice *PriceItem `json:"cidrPrice,omitempty"`

}

// DescribeCidrsRequest 
type DescribeCidrsRequest struct {
    *common.BaseRequest

    // CidrIds 一个或多个待操作的Cidr ID，根据cidrId进行过滤。
    CidrIds []string `json:"cidrIds,omitempty"`

    // RegionId 根据CIDR所在的节点ID进行过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name 根据CIDR名称进行过滤，支持模糊查询。
    Name *string `json:"name,omitempty"`

    // CidrBlock 根据CIDR地址进行过滤。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Source 根据CIDR来源进行过滤。
    Source *string `json:"source,omitempty"`

    // Asn 根据ASN编号进行过滤。
    Asn *int `json:"asn,omitempty"`

    // Anycast 根据是否为Anycast IP进行过滤。
    Anycast *bool `json:"anycast,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小，默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeCidrsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCidrsResponseParams `json:"response,omitempty"`

}

// DescribeCidrsResponseParams 
type DescribeCidrsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 查询CIDR地址的结果数据。
    DataSet []*CidrInfo `json:"dataSet,omitempty"`

}

// CidrInfo CIDR信息详情。
type CidrInfo struct {

    // CidrId CIDR ID。
    CidrId *string `json:"cidrId,omitempty"`

    // RegionId CIDR所属的区域节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Name CIDR的名称。
    Name *string `json:"name,omitempty"`

    // CidrBlock CIDR地址块，例如：10.0.0.0/16。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // TotalCount CIDR中IP地址的总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // Deprecated: UsedCount 已废弃，请不要使用。
    // UsedCount CIDR中已被使用的IP地址数量。
    // 已废弃，请参考`availableCount`。
    UsedCount *int `json:"usedCount,omitempty"`

    // Source CIDR的来源。
    // 如CONSOLE（属于zenlayer）或BYOIP（客户自带IP）。
    Source *string `json:"source,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type EIP网络类型。
    // 表示该CIDR支持的公网IP线路类型。
    // 已废弃，请参考`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType EIP网络类型。
    // 表示该CIDR支持的公网IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Netmask 子网掩码。
    // 表示CIDR的网络位长度。
    Netmask *int `json:"netmask,omitempty"`

    // PoolId Pool的ID。
    // 表示该CIDR所属的公网IP池。
    PoolId *string `json:"poolId,omitempty"`

    // CreateTime CIDR的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime CIDR的到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // ResourceGroupId 该CIDR所属的资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 该CIDR所属资源组的名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Status CIDR的状态。
    Status *string `json:"status,omitempty"`

    // Asn ASN编号。
    // 仅当CIDR来源为BYOIP时存在。
    Asn *int `json:"asn,omitempty"`

    // Anycast 是否为Anycast IP。
    Anycast *bool `json:"anycast,omitempty"`

    // AdvertiseStatus 地址块在所在地域的宣告状态。
    // 仅当CIDR来源为BYOIP且已创建成功时存在，创建中或创建失败时不返回。
    AdvertiseStatus *string `json:"advertiseStatus,omitempty"`

    // Tags 该CIDR地址段关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // AsnObservation ASN观测结果。
    // 仅当CIDR来源为BYOIP时存在。
    AsnObservation *AsnObservationDetail `json:"asnObservation,omitempty"`

    // AvailableCidr 该CIDR当前可创建的网段清单，按掩码长度分组统计数量。
    // 用于创建网段EIP前确认某个掩码长度是否还有可用网段。
    // 无可用网段时为空列表。
    AvailableCidr []*AvailableCidrInfo `json:"availableCidr,omitempty"`

    // AvailableCount CIDR中当前可用的IP地址数量（段内非`.0`/`.255`地址中未被占用的数量）。
    AvailableCount *int `json:"availableCount,omitempty"`

}

// AsnObservationDetail ASN观测详情。
type AsnObservationDetail struct {

    // VerificationStatus ASN 验证状态。
    // RIPE 仅观测到一个 Origin ASN 且与申报 ASN 一致为 agreed；观测到多个 Origin ASN 且其中包含申报 ASN 为 moas。
    VerificationStatus *string `json:"verificationStatus,omitempty"`

    // ObservedPrefix 观测网段。
    ObservedPrefix *string `json:"observedPrefix,omitempty"`

    // PrimarySource 主数据源名称，如RIPE。
    PrimarySource *string `json:"primarySource,omitempty"`

    // PrimaryStatus 主数据源查询状态。
    PrimaryStatus *string `json:"primaryStatus,omitempty"`

    // PrimaryAsns 主数据源观测到的ASN列表。
    PrimaryAsns []int `json:"primaryAsns,omitempty"`

    // SecondarySource 该字段已下线，恒为null。
    SecondarySource *string `json:"secondarySource,omitempty"`

    // SecondaryStatus 该字段已下线，恒为null。
    SecondaryStatus *string `json:"secondaryStatus,omitempty"`

    // SecondaryAsns 该字段已下线，恒为null。
    SecondaryAsns []int `json:"secondaryAsns,omitempty"`

}

// AvailableCidrInfo 指定掩码长度下当前可创建的网段数量。
type AvailableCidrInfo struct {

    // PrefixLength 掩码长度。
    PrefixLength *int `json:"prefixLength,omitempty"`

    // Count 该掩码长度下当前可创建的网段数量。
    Count *int `json:"count,omitempty"`

}

// CreateCidrRequest 
type CreateCidrRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 公网IPv4的网络类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType 公网IPv4的网络类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Netmask CIDR掩码、数量。
    Netmask *NetmaskInfo `json:"netmask,omitempty"`

    // Name CIDR名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    // 默认会将分配的CIDR地址作为名称。
    Name *string `json:"name,omitempty"`

    // ResourceGroupId 资源组ID。
    // 如果不指定，则会加入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // MarketingOptions 市场营销相关的选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建CIDR时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateCidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateCidrResponseParams `json:"response,omitempty"`

}

// CreateCidrResponseParams 
type CreateCidrResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CidrIds 创建的CIDR地址段ID列表。
    CidrIds []string `json:"cidrIds,omitempty"`

}

// ModifyCidrAttributeRequest 
type ModifyCidrAttributeRequest struct {
    *common.BaseRequest

    // CidrId 要修改CIDR地址段的ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

    // Name 要修改的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifyCidrAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteCidrRequest 
type DeleteCidrRequest struct {
    *common.BaseRequest

    // CidrId 要删除的CIDR ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type DeleteCidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DeleteCidrsRequest struct {
    *common.BaseRequest

    // CidrIds 要删除的cidrId列表。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrIds []string `json:"cidrIds,omitempty"`

}

type DeleteCidrsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteCidrsResponseParams `json:"response,omitempty"`

}

// DeleteCidrsResponseParams 
type DeleteCidrsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedCidrIds 操作失败的CIDR ID列表。
    FailedCidrIds []string `json:"failedCidrIds,omitempty"`

}

// RenewIpv6CidrRequest 
type RenewIpv6CidrRequest struct {
    *common.BaseRequest

    // CidrId IPv6地址块ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type RenewIpv6CidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeIpv6CidrsRequest 
type DescribeIpv6CidrsRequest struct {
    *common.BaseRequest

    // CidrIds 根据IPv6 CIDR地址块ID进行过滤。
    CidrIds []string `json:"cidrIds,omitempty"`

    // RegionId 根据CIDR所在的节点ID进行过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name 根据CIDR名称进行过滤，支持模糊查询。
    Name *string `json:"name,omitempty"`

    // CidrBlock 根据CIDR地址进行过滤。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Source 根据CIDR来源进行过滤。
    // CONSOLE表示从Zenlayer购买，BYOIP表示客户自带IP。
    Source *string `json:"source,omitempty"`

    // Asn 根据ASN编号进行过滤。
    Asn *int `json:"asn,omitempty"`

    // Anycast 根据是否为Anycast IP进行过滤。
    Anycast *bool `json:"anycast,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小，默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeIpv6CidrsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeIpv6CidrsResponseParams `json:"response,omitempty"`

}

// DescribeIpv6CidrsResponseParams 
type DescribeIpv6CidrsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 查询IPV6 CIDR地址的结果数据。
    DataSet []*Ipv6CidrInfo `json:"dataSet,omitempty"`

}

// Ipv6CidrInfo IPv6 CIDR信息详情。
type Ipv6CidrInfo struct {

    // CidrId CIDR ID。
    CidrId *string `json:"cidrId,omitempty"`

    // RegionId CIDR所属的区域节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Name CIDR的名称。
    Name *string `json:"name,omitempty"`

    // CidrBlock CIDR地址块，例如：2400:8a00::/28。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Source CIDR的来源。
    // 如CONSOLE（属于zenlayer）或BYOIP（客户自带IP）。
    Source *string `json:"source,omitempty"`

    // NetworkLineType CIDR网络类型。
    // 表示该CIDR支持的公网IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // SubnetIds 子网ID集合。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // NicIds 网卡ID集合。
    NicIds []string `json:"nicIds,omitempty"`

    // Netmask 子网掩码。
    // 表示CIDR的网络位长度。
    Netmask *int `json:"netmask,omitempty"`

    // SubnetMaskLength 该CIDR拆分成子网时使用的掩码长度。
    SubnetMaskLength *int `json:"subnetMaskLength,omitempty"`

    // PoolId Pool的ID。
    // 表示该CIDR所属的公网IP池。
    PoolId *string `json:"poolId,omitempty"`

    // CreateTime CIDR的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime CIDR的到期时间。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // ResourceGroup 该CIDR所属的资源组。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Status CIDR的状态。
    Status *string `json:"status,omitempty"`

    // Asn ASN编号。
    // 仅当CIDR来源为BYOIP时存在。
    Asn *int `json:"asn,omitempty"`

    // Anycast 是否为Anycast IP。
    Anycast *bool `json:"anycast,omitempty"`

    // AdvertiseStatus 地址块在所在地域的宣告状态。
    // 仅当CIDR来源为BYOIP且已创建成功时存在，创建中或创建失败时不返回。
    AdvertiseStatus *string `json:"advertiseStatus,omitempty"`

    // Tags 该CIDR地址段关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // AsnObservation ASN观测结果。
    AsnObservation *AsnObservationDetail `json:"asnObservation,omitempty"`

}

// DeleteIpv6CidrRequest 
type DeleteIpv6CidrRequest struct {
    *common.BaseRequest

    // CidrId IPv6地址块ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type DeleteIpv6CidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewCidrRequest 
type RenewCidrRequest struct {
    *common.BaseRequest

    // CidrId 要恢复的CIDR ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type RenewCidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateByoipRequest 
type CreateByoipRequest struct {
    *common.BaseRequest

    // ByoipList 待创建的BYOIP列表。
    ByoipList []*ByoipCreateItem `json:"byoipList,omitempty"`

    // MarketingInfo 市场营销相关选项。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

    // ResourceGroupId 创建后BYOIP所在的资源组ID。
    // 如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建BYOIP时关联的标签。
    // 注意：关联「标签键」不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

// ByoipCreateItem 创建BYOIP单项。
type ByoipCreateItem struct {

    // CidrBlock 宣告IPv4或IPv6地址段。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // NetworkType 线路类型。
    // IPv6仅支持PremiumBGP。
    NetworkType *string `json:"networkType,omitempty"`

    // RegionId 区域id。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Asn ASN号。
    Asn *int `json:"asn,omitempty"`

    // SubnetMaskLength 该参数仅在`cidrBlock`字段为IPv6地址段时生效。
    // 分配给子网的掩码长度。
    // 必须大于或等于CIDR的掩码长度。
    // 与CIDR掩码长度的差值不超过4，且最大不超过64。
    // 默认为CIDR的掩码长度。
    SubnetMaskLength *int `json:"subnetMaskLength,omitempty"`

    // Anycast 是否以Anycast IP方式宣告。
    // 开启后同一地址段可在多个区域分别宣告。
    // 默认为false。
    Anycast *bool `json:"anycast,omitempty"`

}

type CreateByoipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateByoipResponseParams `json:"response,omitempty"`

}

// CreateByoipResponseParams 
type CreateByoipResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RpkiFailedList RPKI校验失败的BYOIP列表。
    RpkiFailedList []string `json:"rpkiFailedList,omitempty"`

    // IrrFailedList IRR校验失败的BYOIP列表。
    IrrFailedList []string `json:"irrFailedList,omitempty"`

    // ByoipIds 创建成功的BYOIP ID列表。
    ByoipIds []string `json:"byoipIds,omitempty"`

}

type DescribeByoipRegionsRequest struct {
    *common.BaseRequest

}

type DescribeByoipRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeByoipRegionsResponseParams `json:"response,omitempty"`

}

// DescribeByoipRegionsResponseParams 
type DescribeByoipRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Regions 支持售卖BYOIP的区域列表。
    Regions []*Region `json:"regions,omitempty"`

}

// Region 支持售卖BYOIP的区域。
type Region struct {

    // Netmask 支持的网段。
    Netmask *int `json:"netmask,omitempty"`

    // RegionId 支持售卖的区域。
    RegionId *string `json:"regionId,omitempty"`

    // Network 支持的网络类型。
    Network *string `json:"network,omitempty"`

    // IpType 支持的IP类型。
    IpType *string `json:"ipType,omitempty"`

}

// DescribeByoipPriceRequest 
type DescribeByoipPriceRequest struct {
    *common.BaseRequest

    // ByoipList 待询价的BYOIP列表。
    ByoipList []*ByoipPriceItem `json:"byoipList,omitempty"`

}

// ByoipPriceItem BYOIP询价单项。
type ByoipPriceItem struct {

    // CidrBlock 宣告ip段。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // NetworkType 线路类型。
    NetworkType *string `json:"networkType,omitempty"`

    // RegionId 区域id。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeByoipPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeByoipPriceResponseParams `json:"response,omitempty"`

}

// DescribeByoipPriceResponseParams 
type DescribeByoipPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ByoipPrices BYOIP价格列表。
    ByoipPrices []*PriceItem `json:"byoipPrices,omitempty"`

}

// DescribeIpv6CidrPriceRequest 
type DescribeIpv6CidrPriceRequest struct {
    *common.BaseRequest

    // RegionId 查询IPv6 CIDR所在的节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // NetworkLineType 查询IPv6 CIDR的IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Netmask 需要查询的CIDR掩码与数量。
    Netmask *Ipv6NetmaskInfo `json:"netmask,omitempty"`

    // InstanceChargePostpaid 后付费的承诺期设置。
    // 仅支持账号已开通的承诺期时长，需与下单时传入的值一致。
    InstanceChargePostpaid *ChargePostpaid `json:"instanceChargePostpaid,omitempty"`

    // MarketingOptions 市场营销相关的选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

}

// Ipv6NetmaskInfo 描述IPv6 CIDR掩码的信息。
type Ipv6NetmaskInfo struct {

    // Netmask 掩码大小。
    // 各节点实际可售的掩码以`DescribeIpv6CidrNetmasks`的返回为准。
    Netmask *int `json:"netmask,omitempty"`

    // Amount CIDR的数量。
    Amount *int `json:"amount,omitempty"`

}

type DescribeIpv6CidrPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeIpv6CidrPriceResponseParams `json:"response,omitempty"`

}

// DescribeIpv6CidrPriceResponseParams 
type DescribeIpv6CidrPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CidrPrice CIDR的价格信息。
    CidrPrice *PriceItem `json:"cidrPrice,omitempty"`

}

// ModifyIpv6CidrAttributeRequest 
type ModifyIpv6CidrAttributeRequest struct {
    *common.BaseRequest

    // CidrId 要修改的IPv6 CIDR地址段的ID。
    CidrId *string `json:"cidrId,omitempty"`

    // Name 要修改的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifyIpv6CidrAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateIpv6CidrRequest 
type CreateIpv6CidrRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // NetworkLineType 公网IPv6的网络类型。
    // 支持的线路以`DescribeIpv6CidrNetmasks`的返回为准。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Netmask 要购买的CIDR掩码与数量。
    // 需要购买不同掩码的CIDR时请分多次调用。
    Netmask *Ipv6NetmaskInfo `json:"netmask,omitempty"`

    // SubnetMaskLength 该CIDR拆分成子网时使用的掩码长度。
    // 取值范围为`[掩码, 掩码+8]`。
    SubnetMaskLength *int `json:"subnetMaskLength,omitempty"`

    // Name CIDR名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    // 默认会将分配的CIDR地址作为名称。
    Name *string `json:"name,omitempty"`

    // ResourceGroupId 资源组ID。
    // 如果不指定，则会加入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // InstanceChargePostpaid 后付费的承诺期设置。
    // 仅支持账号已开通的承诺期时长。
    InstanceChargePostpaid *ChargePostpaid `json:"instanceChargePostpaid,omitempty"`

    // MarketingOptions 市场营销相关的选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 创建CIDR时关联的标签。
    // 注意：关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateIpv6CidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateIpv6CidrResponseParams `json:"response,omitempty"`

}

// CreateIpv6CidrResponseParams 
type CreateIpv6CidrResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CidrIds 创建的IPv6 CIDR地址段ID列表。
    CidrIds []string `json:"cidrIds,omitempty"`

    // OrderNumber 本次购买生成的订单号。
    OrderNumber *string `json:"orderNumber,omitempty"`

}

// DescribeIpv6CidrNetmasksRequest 
type DescribeIpv6CidrNetmasksRequest struct {
    *common.BaseRequest

    // RegionId 查询IPv6 CIDR所在的节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // InstanceChargePostpaid 后付费的承诺期设置。
    // 指定period时会校验该承诺期是否已开通（未开通返回错误），并按其计算价格，需与询价、下单时传入的值一致；不传或未指定period时按承诺期1个月计算。
    InstanceChargePostpaid *ChargePostpaid `json:"instanceChargePostpaid,omitempty"`

}

type DescribeIpv6CidrNetmasksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeIpv6CidrNetmasksResponseParams `json:"response,omitempty"`

}

// DescribeIpv6CidrNetmasksResponseParams 
type DescribeIpv6CidrNetmasksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NetmaskSet 该节点当前可售的掩码档位列表，按掩码升序排列。
    // 库存为0或未配置售卖价格的掩码不会返回。
    NetmaskSet []*Ipv6CidrNetmaskInfo `json:"netmaskSet,omitempty"`

}

// Ipv6CidrNetmaskInfo IPv6 CIDR某个掩码档位的可售信息。
type Ipv6CidrNetmaskInfo struct {

    // Netmask 掩码大小。
    Netmask *int `json:"netmask,omitempty"`

    // NetworkLineTypes 该掩码下各条线路的库存与单价，按线路枚举顺序排列。
    // 库存为0或未配置售卖价格的线路不会返回。
    NetworkLineTypes []*Ipv6CidrLineTypeInfo `json:"networkLineTypes,omitempty"`

}

// Ipv6CidrLineTypeInfo IPv6 CIDR某个掩码档位下单条线路的可售信息。
type Ipv6CidrLineTypeInfo struct {

    // NetworkLineType IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Stock 该掩码、该线路当前可购买的CIDR数量。
    Stock *int `json:"stock,omitempty"`

    // Price 该掩码、该线路的单价信息。
    Price *PriceItem `json:"price,omitempty"`

}

type DescribeIpv6CidrRegionsRequest struct {
    *common.BaseRequest

}

type DescribeIpv6CidrRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeIpv6CidrRegionsResponseParams `json:"response,omitempty"`

}

// DescribeIpv6CidrRegionsResponseParams 
type DescribeIpv6CidrRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionSet 支持售卖IPv6 CIDR的节点列表。
    RegionSet []*Ipv6CidrRegionItem `json:"regionSet,omitempty"`

}

// Ipv6CidrRegionItem 支持售卖IPv6 CIDR的节点信息。
type Ipv6CidrRegionItem struct {

    // Discount 该节点上IPv6 CIDR商品的折扣，百分比。
    // 100表示无折扣，95表示95折。
    // 未配置折扣时为null。
    Discount *float64 `json:"discount,omitempty"`

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // RegionName 节点名称。
    RegionName *string `json:"regionName,omitempty"`

    // Location 节点所在城市。
    // 例如 asia-east-1 对应 Shanghai。
    // 区域配置缺失时为null。
    Location *string `json:"location,omitempty"`

    // WideRegionName 节点所属大区的标识。
    // 例如 EMEA。
    WideRegionName *string `json:"wideRegionName,omitempty"`

    // WideRegionTitle 节点所属大区的展示名。
    // 例如 Europe and Middle East。
    WideRegionTitle *string `json:"wideRegionTitle,omitempty"`

    // AdministrativeRegion 节点所属的行政区划。
    // 区域配置缺失时为null。
    AdministrativeRegion *string `json:"administrativeRegion,omitempty"`

}

type DescribeByoipRegionAvailabilityRequest struct {
    *common.BaseRequest

}

type DescribeByoipRegionAvailabilityResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeByoipRegionAvailabilityResponseParams `json:"response,omitempty"`

}

// DescribeByoipRegionAvailabilityResponseParams 
type DescribeByoipRegionAvailabilityResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Regions 区域的BYOIP支持情况列表。
    Regions []*ByoipRegionAvailability `json:"regions,omitempty"`

}

// ByoipRegionAvailability 区域的BYOIP支持情况。
type ByoipRegionAvailability struct {

    // RegionId 区域ID。
    RegionId *string `json:"regionId,omitempty"`

    // Location 区域所在城市。
    Location *string `json:"location,omitempty"`

    // LineAvailabilities 各线路的BYOIP支持状态。
    LineAvailabilities []*ByoipLineAvailability `json:"lineAvailabilities,omitempty"`

}

// ByoipLineAvailability 线路的BYOIP支持状态。
type ByoipLineAvailability struct {

    // Network 网络线路类型。
    Network *string `json:"network,omitempty"`

    // Status 支持状态。
    Status *string `json:"status,omitempty"`

}

// WithdrawCidrAdvertisementRequest 
type WithdrawCidrAdvertisementRequest struct {
    *common.BaseRequest

    // CidrId 要撤销宣告的IPv4 CIDR地址块ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type WithdrawCidrAdvertisementResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ResumeCidrAdvertisementRequest 
type ResumeCidrAdvertisementRequest struct {
    *common.BaseRequest

    // CidrId 要恢复宣告的IPv4 CIDR地址块ID。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type ResumeCidrAdvertisementResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// WithdrawIpv6CidrAdvertisementRequest 
type WithdrawIpv6CidrAdvertisementRequest struct {
    *common.BaseRequest

    // CidrId 要撤销宣告的IPv6 CIDR地址块ID。
    // 可通过调用 **DescribeIpv6Cidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type WithdrawIpv6CidrAdvertisementResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ResumeIpv6CidrAdvertisementRequest 
type ResumeIpv6CidrAdvertisementRequest struct {
    *common.BaseRequest

    // CidrId 要恢复宣告的IPv6 CIDR地址块ID。
    // 可通过调用 **DescribeIpv6Cidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

}

type ResumeIpv6CidrAdvertisementResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeEipNetworkLineTypesRequest 
type DescribeEipNetworkLineTypesRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 不传则返回所有节点支持的线路类型。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeEipNetworkLineTypesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipNetworkLineTypesResponseParams `json:"response,omitempty"`

}

// DescribeEipNetworkLineTypesResponseParams 
type DescribeEipNetworkLineTypesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionNetworkLineTypes 各节点支持的IP线路类型列表。
    RegionNetworkLineTypes []*EipRegionNetworkLineType `json:"regionNetworkLineTypes,omitempty"`

}

// EipRegionNetworkLineType 节点与其支持的IP线路类型映射。
type EipRegionNetworkLineType struct {

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // NetworkLineTypes 该节点支持的IP线路类型列表。
    NetworkLineTypes []string `json:"networkLineTypes,omitempty"`

}

type DescribeEipRegionsRequest struct {
    *common.BaseRequest

}

type DescribeEipRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipRegionsResponseParams `json:"response,omitempty"`

}

// DescribeEipRegionsResponseParams 
type DescribeEipRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 支持售卖EIP的节点ID。
    RegionIds []string `json:"regionIds,omitempty"`

}

// DescribeEipInternetChargeTypesRequest 
type DescribeEipInternetChargeTypesRequest struct {
    *common.BaseRequest

    // RegionId 查询的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type EIP IP线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType EIP IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

}

type DescribeEipInternetChargeTypesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipInternetChargeTypesResponseParams `json:"response,omitempty"`

}

// DescribeEipInternetChargeTypesResponseParams 
type DescribeEipInternetChargeTypesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InternetChargeTypes IP支持的网络计费方式。
    InternetChargeTypes []string `json:"internetChargeTypes,omitempty"`

}

// DescribeEipRemoteRegionsRequest 
type DescribeEipRemoteRegionsRequest struct {
    *common.BaseRequest

    // RegionId 查询的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type EIP IP线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType EIP IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

}

type DescribeEipRemoteRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipRemoteRegionsResponseParams `json:"response,omitempty"`

}

// DescribeEipRemoteRegionsResponseParams 
type DescribeEipRemoteRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PeerRegionIds 支持的远端的节点ID列表。
    PeerRegionIds []string `json:"peerRegionIds,omitempty"`

}

// DescribeEipPriceRequest 
type DescribeEipPriceRequest struct {
    *common.BaseRequest

    // RegionId 创建EIP所在的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // InternetChargeType 公网弹性IP的网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Amount 需要创建EIP的数量。
    Amount *int `json:"amount,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 公网弹性IP的线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType 公网弹性IP的线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Bandwidth 公网弹性IP的带宽限速。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // FlowPackage 弹性公网IP的流量包大小。
    // 单位为TB。
    // 值要求为0或0.1的倍数。
    // 当网络计费方式为流量计费(`ByTrafficPackage`)时需要指定。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

    // CidrId 指定CIDR ID，使用CIDR内分配弹性IP。
    // 该字段和`eipV4Type`不能同时指定。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

    // ClusterId 共享带宽包ID。
    // 当指定`peerRegionId`且网络计费方式为共享带宽包计费(`BandwidthCluster`)时需要指定。
    ClusterId *string `json:"clusterId,omitempty"`

    // PeerRegionId 远端的节点ID。
    PeerRegionId *string `json:"peerRegionId,omitempty"`

}

type DescribeEipPriceResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipPriceResponseParams `json:"response,omitempty"`

}

// DescribeEipPriceResponseParams 
type DescribeEipPriceResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EipPrice 公网弹性IP的保留价格。
    // 如果是通过cidr创建，则保留价格为null。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // BandwidthPrice 公网弹性IP的带宽价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // BandwidthPrices 各流量方向的带宽价格明细。
    // PathBasedBandwidthIP线路返回多项（bandwidthPrice为null）；其他线路返回单项（trafficType=ALL）。
    BandwidthPrices []*BandwidthPriceResponseItem `json:"bandwidthPrices,omitempty"`

    // RemoteBandwidthPrice Remote IPT的带宽价格。
    RemoteBandwidthPrice *PriceItem `json:"remoteBandwidthPrice,omitempty"`

}

// DescribeEipsRequest 
type DescribeEipsRequest struct {
    *common.BaseRequest

    // EipIds 按照EIP的唯一ID过滤。
    EipIds []string `json:"eipIds,omitempty"`

    // RegionId 按照EIP所属节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name 按照EIP的显示名称过滤，该字段支持模糊匹配。
    Name *string `json:"name,omitempty"`

    // Status 按照EIP的状态过滤。
    Status *string `json:"status,omitempty"`

    // IsDefault 按照EIP的默认属性进行过滤。
    IsDefault *bool `json:"isDefault,omitempty"`

    // IsCustomized 按照EIP是否为自定义地址过滤。
    // true 表示只返回从默认EIP池中手动指定公网IP的EIP。
    IsCustomized *bool `json:"isCustomized,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // PrivateIpAddress 按照EIP绑定的内网IP过滤。
    PrivateIpAddress *string `json:"privateIpAddress,omitempty"`

    // IpAddress 按照EIP的IP过滤。
    IpAddress *string `json:"ipAddress,omitempty"`

    // IpAddresses 按照EIP的IP列表过滤。
    IpAddresses []string `json:"ipAddresses,omitempty"`

    // InstanceId 按照EIP绑定的实例ID过滤。
    // 该字段过滤出该实例所绑定的网卡上的EIP。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // AssociatedId 按照EIP绑定的资源ID过滤。
    AssociatedId *string `json:"associatedId,omitempty"`

    // CidrIds 按照EIP所属的CIDR ID过滤。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrIds []string `json:"cidrIds,omitempty"`

    // Anycast 按照EIP是否为Anycast IP过滤。
    Anycast *bool `json:"anycast,omitempty"`

    // ResourceGroupId 按照EIP所属的资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

    // InternetChargeType 按照EIP的网络计费方式过滤。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // PrefixLength 按照EIP的掩码长度过滤。
    // 32表示单IP，20–31表示网段。
    PrefixLength *int `json:"prefixLength,omitempty"`

}

type DescribeEipsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipsResponseParams `json:"response,omitempty"`

}

// DescribeEipsResponseParams 
type DescribeEipsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的EIP总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的EIP列表。
    DataSet []*EipInfo `json:"dataSet,omitempty"`

}

// EipInfo 描述公网弹性IP的基本信息，包括IPv4地址，IP绑定的关系。
type EipInfo struct {

    // EipId EIP的唯一ID。
    EipId *string `json:"eipId,omitempty"`

    // Name EIP的名称。
    Name *string `json:"name,omitempty"`

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // PeerRegionId 对端节点ID。
    // 仅当IP为Remote IP时该字段有效。
    PeerRegionId *string `json:"peerRegionId,omitempty"`

    // IsDefault 是否是默认类型。
    IsDefault *bool `json:"isDefault,omitempty"`

    // IsCustomized 是否为自定义地址。
    // true 表示该EIP的公网IP是从默认EIP池中手动指定的，计入自定义地址EIP配额；来自CIDR的EIP恒为false。
    IsCustomized *bool `json:"isCustomized,omitempty"`

    // Status EIP的状态。
    Status *string `json:"status,omitempty"`

    // PublicIpAddresses 公网IP地址。
    PublicIpAddresses []string `json:"publicIpAddresses,omitempty"`

    // PrivateIpAddress EIP绑定的内网IP地址。
    PrivateIpAddress *string `json:"privateIpAddress,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type EIP网络类型。
    // 表示该CIDR支持的公网IP线路类型。
    // 已废弃，请参考`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType EIP网络类型。
    // 表示该CIDR支持的公网IP线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // InternetChargeType EIP的网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // CidrId EIP来自的CIDR地址段ID。
    CidrId *string `json:"cidrId,omitempty"`

    // Anycast 是否为Anycast IP。
    // 取所属CIDR地址段的标记，不来自CIDR的EIP为false。
    Anycast *bool `json:"anycast,omitempty"`

    // Deprecated: NicId 已废弃，请不要使用。
    // NicId EIP关联的网卡ID。
    // 该字段已废弃，请使用`associatedId`字段。
    NicId *string `json:"nicId,omitempty"`

    // AssociatedId EIP绑定的资源ID。
    // 可能为负载均衡ID、网卡ID或者NAT网关ID。
    AssociatedId *string `json:"associatedId,omitempty"`

    // AssociatedType EIP资源类型。
    // 可能为负载均衡ID、网卡ID或者NAT网关ID。
    AssociatedType *string `json:"associatedType,omitempty"`

    // InstanceId EIP绑定的实例ID。
    // 当且仅当`associatedType`字段为`NIC`时可能有值。
    InstanceId *string `json:"instanceId,omitempty"`

    // BindType EIP绑定类型。
    BindType *string `json:"bindType,omitempty"`

    // FlowPackage EIP流量包大小。
    // 仅当网络计费方式为流量计费时可取到值。
    // 该字段可能为null。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

    // FlowPackages EIP多方向流量包列表。
    // 仅当网络计费方式为流量计费时可取到值。
    // 该字段可能为null。
    FlowPackages []*FlowPackageResponseItem `json:"flowPackages,omitempty"`

    // Bandwidth EIP的带宽限速。
    // 单位为Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // EipGeoRefs EIP的地理位置信息。
    EipGeoRefs []*EipGeoInfo `json:"eipGeoRefs,omitempty"`

    // BlockInfoList EIP的封堵阈值。
    BlockInfoList []*BlockInfo `json:"blockInfoList,omitempty"`

    // CreateTime EIP的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime EIP的到期时间。
    // 该字段可能为null。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // ResourceGroupId EIP关联的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName EIP关联的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // BandwidthCluster EIP关联的带宽组ID。
    BandwidthCluster *BandwidthClusterInfo `json:"bandwidthCluster,omitempty"`

    // Tags EIP关联的标签。
    Tags *Tags `json:"tags,omitempty"`

    // OperationInfo EIP的带宽、流量包操作状态。
    OperationInfo *OperationInfo `json:"operationInfo,omitempty"`

    // PrefixLength 掩码长度。
    // 32表示单IP，25–31表示IP块。
    PrefixLength *int `json:"prefixLength,omitempty"`

}

// FlowPackageResponseItem 流量包明细。
type FlowPackageResponseItem struct {

    // TrafficType 流量方向类型。
    // LOCAL：境内；INTERNATIONAL：境外；ALL：全部方向。
    TrafficType *string `json:"trafficType,omitempty"`

    // FlowPackage 该方向的流量包大小，单位TB。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

}

// EipGeoInfo 基于DB-IP/ipdata/... 第三方IP数据库服务商查询到的IP地理信息结果。
type EipGeoInfo struct {

    // MaxMind 从MaxMind查询的地理信息。
    MaxMind *string `json:"maxMind,omitempty"`

    // IpInfo 从IPinfo(ipinfo.io)查询的地理信息。
    IpInfo *string `json:"ipInfo,omitempty"`

    // DbIp 从DB-IP(db-ip.com)查询的地理信息。
    DbIp *string `json:"dbIp,omitempty"`

    // IpData 从ipData(ipdata.co)查询的地理信息。
    IpData *string `json:"ipData,omitempty"`

    // IpGeoLocation 从IpGeoLocation查询的地理信息。
    IpGeoLocation *string `json:"ipGeoLocation,omitempty"`

    // Standard 需要查询EIP的所在的地理信息。
    Standard *string `json:"standard,omitempty"`

    // IsConsistent 查询地理信息是否和所在的地理信息一致。
    IsConsistent *bool `json:"isConsistent,omitempty"`

}

// BlockInfo ip封堵信息详情。
type BlockInfo struct {

    // Ip 被封堵的IP地址。
    // 网段（IP块）类型的EIP为该网段的CIDR，阈值作用于段内每个IP。
    Ip *string `json:"ip,omitempty"`

    // Bps 单位bps。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 单位pps。
    Pps *int64 `json:"pps,omitempty"`

    // InCps 单位个。
    InCps *int64 `json:"inCps,omitempty"`

    // OutCps 单位个。
    OutCps *int64 `json:"outCps,omitempty"`

    // Enable 是否启用特定阈值。
    Enable *bool `json:"enable,omitempty"`

}

// BandwidthClusterInfo 描述带宽组的基本信息。
type BandwidthClusterInfo struct {

    // BandwidthClusterId 共享带宽包ID。
    BandwidthClusterId *string `json:"bandwidthClusterId,omitempty"`

    // BandwidthClusterName 共享带宽包名称。
    BandwidthClusterName *string `json:"bandwidthClusterName,omitempty"`

}

// OperationInfo 操作详情。
type OperationInfo struct {

    // Operation 操作动作。取值范围：`ModifyBandwidth`（调整带宽）、`ModifyFlowPackage`（调整流量包）。
    Operation *string `json:"operation,omitempty"`

    // Status 操作状态。取值范围：`OPERATING`（操作中）、`FAILED`（操作失败）。
    Status *string `json:"status,omitempty"`

}

// CreateEipsRequest 
type CreateEipsRequest struct {
    *common.BaseRequest

    // RegionId 创建EIP所在的节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name EIP的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // InternetChargeType 公网弹性IP的网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Amount 需要创建EIP的数量。
    Amount *int `json:"amount,omitempty"`

    // PrefixLength 掩码长度，取值范围20–32，默认32。
    // 指定小于32时，创建EIP Block资源，必须同时指定`cidrId`，且不能小于所选CIDR自身的掩码长度。
    PrefixLength *int `json:"prefixLength,omitempty"`

    // Deprecated: EipV4Type 已废弃，请不要使用。
    // EipV4Type 公网弹性IP的线路类型。
    // 已废弃，请使用`networkLineType`。
    EipV4Type *string `json:"eipV4Type,omitempty"`

    // NetworkLineType 公网弹性IP的线路类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // Deprecated: PrimaryIsp 已废弃，请不要使用。
    // PrimaryIsp 主公网IP的运营商。
    // 已废弃，该参数不再生效，传值将被忽略。
    // 请使用`networkLineType`指定线路类型。
    PrimaryIsp *string `json:"primaryIsp,omitempty"`

    // Bandwidth 公网弹性IP的带宽限速。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // CidrId 指定CIDR ID，使用CIDR内分配弹性IP。
    // 该字段和`eipV4Type`不能同时指定。
    // 可通过调用 **DescribeCidrs** 获取。
    CidrId *string `json:"cidrId,omitempty"`

    // PublicIp 指定公网起始地址开始创建弹性IP。
    // 不指定`cidrId`时，从公网IP池按此地址开始顺序分配（仅支持`prefixLength`为32）；指定`cidrId`时，从该CIDR内按此地址开始分配。
    // `prefixLength`为32时填纯IPv4地址；`prefixLength`小于32时必须同时指定`cidrId`，填带掩码的起始网段（掩码须与`prefixLength`一致，如`88.0.5.64/26`）。
    // 指定`cidrId`时，该起始地址/网段必须是所选CIDR当前可分配的候选之一。
    // 不指定`cidrId`时，创建的IP数量计入自定义地址EIP配额（`ZEC_Custom_address_EIPs_per_team`）；指定`cidrId`时不占用该配额。
    PublicIp *string `json:"publicIp,omitempty"`

    // ResourceGroupId 弹性公网IP所放的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // FlowPackage 弹性公网IP的流量包大小。
    // 单位为TB。
    // 值要求为0或0.1的倍数。
    // 当网络计费方式为流量计费(`ByTrafficPackage`)时需要指定。
    // 仅当计费周期为月时支持设置，小时计费不支持。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

    // ClusterId 共享带宽包ID。
    // 当网络计费方式为共享带宽包计费(`BandwidthCluster`)时需要指定，须为本账号下的共享带宽包，且其城市与线路须与弹性公网IP（`Remote EIP`为远端节点）一致。
    ClusterId *string `json:"clusterId,omitempty"`

    // PeerRegionId 远端的节点ID。
    PeerRegionId *string `json:"peerRegionId,omitempty"`

    // MarketingOptions 市场营销的相关选项。
    MarketingOptions *MarketingInfo `json:"marketingOptions,omitempty"`

    // Tags 弹性公网IP绑定的标签。
    // 注意：实例关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // InstanceId 要绑定的实例ID。
    // 本批次创建的EIP全部绑定到该实例。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceIds 要绑定的实例ID集合。
    // 数量需要与`amount`字段一致，每个EIP各绑定一个不同实例；与`instanceId`同时传递时以`instanceId`为准。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // BindType 绑定类型。
    // 当指定`instanceIds`时生效。
    // 默认为普通NAT模式。
    // `prefixLength`小于32（EIP Block）时只能为`Passthrough`。
    BindType *string `json:"bindType,omitempty"`

    // RateLimitMode 限速模式。
    // `STRICT`严格模式必须同时指定`bandwidth`。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // DryRun 是否只预检本次请求。
    // 为`true`时只做受理校验（带宽与流量包上限、共享带宽包、配额、库存等），不预占地址、不创建弹性公网IP、不产生订单；校验不通过时返回对应错误码，通过时`eipIds`为空列表、`orderNumber`为空。
    // 库存在预检之后仍可能被占用，实际创建时仍可能因库存不足失败。
    DryRun *bool `json:"dryRun,omitempty"`

}

type CreateEipsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateEipsResponseParams `json:"response,omitempty"`

}

// CreateEipsResponseParams 
type CreateEipsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EipIds 创建的弹性公网IP ID列表。
    // `dryRun`为`true`时为空列表。
    EipIds []string `json:"eipIds,omitempty"`

    // OrderNumber 本次创建的订单编号。
    // `dryRun`为`true`时为空。
    OrderNumber *string `json:"orderNumber,omitempty"`

}

// ModifyEipAttributeRequest 
type ModifyEipAttributeRequest struct {
    *common.BaseRequest

    // EipId 公网弹性IP的ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // Name 公网弹性IP的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifyEipAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AvailableLanIpRequest 
type AvailableLanIpRequest struct {
    *common.BaseRequest

    // EipId 待查询的弹性公网IP的ID。
    // 接口将返回与该EIP同地域子网下的所有可绑定vNIC及内网IP。
    // 可通过 **DescribeEips** 接口获取EIP ID。
    EipId *string `json:"eipId,omitempty"`

}

type AvailableLanIpResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AvailableLanIpResponseParams `json:"response,omitempty"`

}

// AvailableLanIpResponseParams 
type AvailableLanIpResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // LanIps 可与指定EIP绑定的vNIC与内网IP组合列表。
    LanIps []*PrivateIpInfo `json:"lanIps,omitempty"`

}

// PrivateIpInfo 公网弹性IP可以绑定的网卡及内网信息。
type PrivateIpInfo struct {

    // LanIp 该vNIC上已分配的内网IPv4地址，可用于与指定EIP进行绑定。
    LanIp *string `json:"lanIp,omitempty"`

    // NicId 弹性网卡（vNIC）的ID。
    NicId *string `json:"nicId,omitempty"`

    // NicName 弹性网卡（vNIC）的名称。
    NicName *string `json:"nicName,omitempty"`

    // InstanceId vNIC所挂载实例的ID。
    // 若vNIC未挂载至任何实例，则为null。
    InstanceId *string `json:"instanceId,omitempty"`

    // InstanceName vNIC所挂载实例的名称。
    // 若vNIC未挂载至任何实例，则为null。
    InstanceName *string `json:"instanceName,omitempty"`

}

// AssociateEipAddressRequest 
type AssociateEipAddressRequest struct {
    *common.BaseRequest

    // LoadBalancerId 负载均衡实例的ID。
    // 仅`ipStackType`为`IPv4`的负载均衡可绑定弹性IP——负载均衡只支持单栈，`IPv6`的公网地址通过 **zlb:AssignLoadBalancerIpv6** 接口分配。
    LoadBalancerId *string `json:"loadBalancerId,omitempty"`

    // NicId 虚拟网卡的ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // LanIp 要绑定的网卡上的内网IP地址。
    // 当EIP绑定的是网卡时，该字段不能为空。
    LanIp *string `json:"lanIp,omitempty"`

    // NatId NAT网关的ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatId *string `json:"natId,omitempty"`

    // EipIds 要绑定的EIP的ID。
    // EIP必须是未绑定状态。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // HaVipId 高可用虚拟IP的ID。
    // 可通过调用 **DescribeHaVips** 获取。
    HaVipId *string `json:"haVipId,omitempty"`

    // BindType 绑定类型。
    // 当绑定的是网卡时生效。
    BindType *string `json:"bindType,omitempty"`

}

type AssociateEipAddressResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AssociateEipAddressResponseParams `json:"response,omitempty"`

}

// AssociateEipAddressResponseParams 
type AssociateEipAddressResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedEipIds 绑定失败的IP。
    FailedEipIds []string `json:"failedEipIds,omitempty"`

}

// UnassociateEipAddressRequest 
type UnassociateEipAddressRequest struct {
    *common.BaseRequest

    // EipIds 要解绑的弹性公网IP的ID列表。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

}

type UnassociateEipAddressResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *UnassociateEipAddressResponseParams `json:"response,omitempty"`

}

// UnassociateEipAddressResponseParams 
type UnassociateEipAddressResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedEipIds 操作失败的弹性IP的ID集合。
    FailedEipIds []string `json:"failedEipIds,omitempty"`

}

// ReplaceEipAddressRequest 
type ReplaceEipAddressRequest struct {
    *common.BaseRequest

    // ReplaceIps 需要替换的弹性公网IP信息。
    ReplaceIps []*ReplaceIp `json:"replaceIps,omitempty"`

}

// ReplaceIp 替换的公网IP信息。
type ReplaceIp struct {

    // EipId 需要替换的弹性公网IP ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // Deprecated: OwnIp 已废弃，请不要使用。
    // OwnIp 原IP地址。
    // 已废弃。
    OwnIp *string `json:"ownIp,omitempty"`

    // TargetIp 需要变更的目标IP。
    // 如果未指定，将由系统随机分配。
    // 不能以`.0`或`.255`结尾（网络地址/广播地址不可用）。
    // 指定后该EIP计入自定义地址EIP配额（`ZEC_Custom_address_EIPs_per_team`），若该EIP当前已是自定义地址则不额外占用；未指定时释放其占用的配额。
    TargetIp *string `json:"targetIp,omitempty"`

}

type ReplaceEipAddressResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ReplaceEipAddressResponseParams `json:"response,omitempty"`

}

// ReplaceEipAddressResponseParams 
type ReplaceEipAddressResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedEipIds 替换失败的IP的ID集合。
    FailedEipIds []string `json:"failedEipIds,omitempty"`

}

// ChangeEipInternetChargeTypeRequest 
type ChangeEipInternetChargeTypeRequest struct {
    *common.BaseRequest

    // EipId 要操作的公网弹性IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // InternetChargeType 要变更的目标网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // FlowPackage 流量包大小。
    // 单位：TB。
    // 网络计费方式为流量包计费（`ByTrafficPackage`）时需指定。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

    // Bandwidth 带宽限速。
    // 单位：Mbps。
    // 网络计费方式为按带宽计费（`ByBandwidth`）时需指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // Deprecated: BandwidthCap 已废弃，请不要使用。
    // BandwidthCap 已废弃，该参数不再生效。
    BandwidthCap *int `json:"bandwidthCap,omitempty"`

    // ClusterId 共享带宽包ID。
    // 变更为共享带宽包计费时需指定。
    ClusterId *string `json:"clusterId,omitempty"`

}

type ChangeEipInternetChargeTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ChangeEipInternetChargeTypeResponseParams `json:"response,omitempty"`

}

// ChangeEipInternetChargeTypeResponseParams 
type ChangeEipInternetChargeTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 变更可能产生的订单号。
    OrderNumber *string `json:"orderNumber,omitempty"`

}

// ModifyEipBandwidthRequest 
type ModifyEipBandwidthRequest struct {
    *common.BaseRequest

    // EipId EIP唯一标识ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // Bandwidth 调整带宽限速的目标值。
    // 单位Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // Deprecated: CommitBandwidth 已废弃，请不要使用。
    // CommitBandwidth 已废弃，该参数不再生效，传值将被忽略。
    // 已配置突发带宽的EIP保持原值不变；若本次`bandwidth`超过原突发带宽，突发带宽将自动上调至与`bandwidth`一致。
    CommitBandwidth *int `json:"commitBandwidth,omitempty"`

}

type ModifyEipBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ChangeEipBindTypeRequest 
type ChangeEipBindTypeRequest struct {
    *common.BaseRequest

    // EipId 要更换绑定模式的EIP ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // BindType 绑定类型。
    // 当绑定的是网卡或HaVip时生效。
    // 默认为普通NAT模式。
    BindType *string `json:"bindType,omitempty"`

}

type ChangeEipBindTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ConfigEipProbeRequest 
type ConfigEipProbeRequest struct {
    *common.BaseRequest

    // EipId 配置公网探测的EIP ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // DisableIcmp 是否禁用ICMP。
    DisableIcmp *bool `json:"disableIcmp,omitempty"`

    // TcpPort TCP探测端口。
    // 取值范围：1~65535。
    // 不传表示不开启。
    TcpPort *int `json:"tcpPort,omitempty"`

}

type ConfigEipProbeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ConfigEipEgressIpRequest 
type ConfigEipEgressIpRequest struct {
    *common.BaseRequest

    // EipId 要作为出口的公网弹性IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

}

type ConfigEipEgressIpResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteEipRequest 
type DeleteEipRequest struct {
    *common.BaseRequest

    // EipId 要删除弹性公网IP的ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

}

type DeleteEipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewEipRequest 
type RenewEipRequest struct {
    *common.BaseRequest

    // EipId 要恢复弹性公网IP的ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

}

type RenewEipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeEipTrafficRequest 
type DescribeEipTrafficRequest struct {
    *common.BaseRequest

    // EipId 要查询的弹性IP ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // StartTime 查询开始时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Step 查询数据点间隔。
    // 单位为分钟。
    // 支持参数：1,5。
    Step *int `json:"step,omitempty"`

    // WanIp 指定IP查询，可以指定IP地址查询流量。
    WanIp *string `json:"wanIp,omitempty"`

    // Direction 流量方向。
    // 仅PathBasedBandwidthIP类型有效；不传则返回全部方向数据。
    Direction *string `json:"direction,omitempty"`

}

type DescribeEipTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipTrafficResponseParams `json:"response,omitempty"`

}

// DescribeEipTrafficResponseParams 
type DescribeEipTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataList 查询的数据点。
    DataList []*EipTrafficData `json:"dataList,omitempty"`

    // In95 入方向带宽95值。
    // 单位：bps。
    In95 *int64 `json:"in95,omitempty"`

    // InAvg 入方向带宽平均值。
    // 单位：bps。
    InAvg *int64 `json:"inAvg,omitempty"`

    // InMax 入方向带宽的最大值。
    // 单位：bps。
    InMax *int64 `json:"inMax,omitempty"`

    // InMin 入方向带宽的最小值。
    // 单位：bps。
    InMin *int64 `json:"inMin,omitempty"`

    // InTotal 入方向的总字节。
    // 单位：Byte。
    InTotal *int64 `json:"inTotal,omitempty"`

    // Out95 出方向带宽95值。
    // 单位：bps。
    Out95 *int64 `json:"out95,omitempty"`

    // OutAvg 出方向带宽平均值。
    // 单位：bps。
    OutAvg *int64 `json:"outAvg,omitempty"`

    // OutMax 出方向带宽最大值。
    // 单位：bps。
    OutMax *int64 `json:"outMax,omitempty"`

    // OutMin 出方向带宽最小值。
    // 单位：bps。
    OutMin *int64 `json:"outMin,omitempty"`

    // OutTotal 入方向的总字节。
    // 单位：bps。
    OutTotal *int64 `json:"outTotal,omitempty"`

}

// EipTrafficData 描述IP带宽的数据点信息。包括出/入方向的带宽。
type EipTrafficData struct {

    // InternetRX 入方向带宽值。
    // 单位：bps。
    InternetRX *int64 `json:"internetRX,omitempty"`

    // InternetTX 出方向带宽值。
    // 单位：bps。
    InternetTX *int64 `json:"internetTX,omitempty"`

    // Time 数据时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    Time *string `json:"time,omitempty"`

}

// DescribeEipMonitorDataRequest 
type DescribeEipMonitorDataRequest struct {
    *common.BaseRequest

    // EipId EIP唯一标识ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // MetricType EIP监控指标类型。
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

    // Direction 流量方向。
    // 仅PathBasedBandwidthIP类型有效；不传则返回全部方向数据。
    Direction *string `json:"direction,omitempty"`

}

type DescribeEipMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeEipMonitorDataResponseParams 
type DescribeEipMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InMaxValue 入方向最大值。
    InMaxValue *float64 `json:"inMaxValue,omitempty"`

    // InAvgValue 入方向平均值。
    InAvgValue *float64 `json:"inAvgValue,omitempty"`

    // InMinValue 入方向最小值。
    InMinValue *float64 `json:"inMinValue,omitempty"`

    // InTotalValue 入方向总和值。
    InTotalValue *float64 `json:"inTotalValue,omitempty"`

    // OutMaxValue 出方向最大值。
    OutMaxValue *float64 `json:"outMaxValue,omitempty"`

    // OutAvgValue 出方向平均值。
    OutAvgValue *float64 `json:"outAvgValue,omitempty"`

    // OutMinValue 出方向最小值。
    OutMinValue *float64 `json:"outMinValue,omitempty"`

    // OutTotalValue 出方向总和值。
    OutTotalValue *float64 `json:"outTotalValue,omitempty"`

    // LoseOutMaxValue 丢失出方向最大值。
    LoseOutMaxValue *float64 `json:"loseOutMaxValue,omitempty"`

    // LoseOutMinValue 丢失出方向最小值。
    LoseOutMinValue *float64 `json:"loseOutMinValue,omitempty"`

    // LoseOutTotalValue 丢失出方向总和值。
    LoseOutTotalValue *float64 `json:"loseOutTotalValue,omitempty"`

    // LoseInMaxValue 丢失入方向最大值。
    LoseInMaxValue *float64 `json:"loseInMaxValue,omitempty"`

    // LoseInMinValue 丢失入方向最小值。
    LoseInMinValue *float64 `json:"loseInMinValue,omitempty"`

    // LoseInTotalValue 丢失入方向总和值。
    LoseInTotalValue *float64 `json:"loseInTotalValue,omitempty"`

    // DataList 监控数据集合。
    DataList []*EipMetricValue `json:"dataList,omitempty"`

}

// EipMetricValue 描述EIP的监控指标数据。
type EipMetricValue struct {

    // Time 数据点时间。
    Time *string `json:"time,omitempty"`

    // InValue 入方向值。
    InValue *float64 `json:"inValue,omitempty"`

    // OutValue 出方向值。
    OutValue *float64 `json:"outValue,omitempty"`

    // LoseIn 丢失入方向值。
    LoseIn *float64 `json:"loseIn,omitempty"`

    // LoseOut 丢失出方向值。
    LoseOut *float64 `json:"loseOut,omitempty"`

}

// ModifyEipBandwidthLimitModeRequest 
type ModifyEipBandwidthLimitModeRequest struct {
    *common.BaseRequest

    // EipId 弹性公网IP的唯一ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // RateLimitMode 新的限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type ModifyEipBandwidthLimitModeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// InquiryPriceModifyEipBandwidthRequest 
type InquiryPriceModifyEipBandwidthRequest struct {
    *common.BaseRequest

    // EipId 要操作的公网弹性IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // Bandwidth 调整后的带宽上限。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type InquiryPriceModifyEipBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyEipBandwidthResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyEipBandwidthResponseParams 
type InquiryPriceModifyEipBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EipPrice 公网弹性IP的保留价格。
    // 通过CIDR创建的IP保留价格为null。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // BandwidthPrice 公网弹性IP的带宽价格。
    // PathBasedBandwidthIP线路时为null，详见`bandwidthPrices`。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // BandwidthPrices 各流量方向的带宽价格明细。
    // PathBasedBandwidthIP线路返回多项；其他线路返回单项（trafficType=ALL）。
    BandwidthPrices []*BandwidthPriceResponseItem `json:"bandwidthPrices,omitempty"`

    // RemoteBandwidthPrice Remote IPT的带宽价格。
    // EIP未开启Remote IPT时为null。
    RemoteBandwidthPrice *PriceItem `json:"remoteBandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *EipPreviousPrices `json:"previousPrices,omitempty"`

}

// EipPreviousPrices 变更前各计费项当前生效的价格。
type EipPreviousPrices struct {

    // EipPrice 变更前公网弹性IP的保留价格。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // BandwidthPrice 变更前公网弹性IP的带宽价格。
    // 与顶层同义：PathBasedBandwidthIP线路时为null，明细见`previousPrices.bandwidthPrices`。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // BandwidthPrices 变更前各流量方向的带宽价格明细，与顶层`bandwidthPrices`按`trafficType`一一对应。
    BandwidthPrices []*BandwidthPriceResponseItem `json:"bandwidthPrices,omitempty"`

    // RemoteBandwidthPrice 变更前Remote IPT的带宽价格。
    // EIP未开启Remote IPT时为null。
    RemoteBandwidthPrice *PriceItem `json:"remoteBandwidthPrice,omitempty"`

}

// InquiryPriceModifyEipFlowPackageRequest 
type InquiryPriceModifyEipFlowPackageRequest struct {
    *common.BaseRequest

    // EipId 要操作的公网弹性IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // FlowPackage 调整后的流量包大小。
    // 单位：TB，为0或0.1的倍数。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

}

type InquiryPriceModifyEipFlowPackageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyEipFlowPackageResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyEipFlowPackageResponseParams 
type InquiryPriceModifyEipFlowPackageResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EipPrice 公网弹性IP的保留价格。
    // 通过CIDR创建的IP保留价格为null。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // BandwidthPrice 公网弹性IP的带宽价格。
    // PathBasedBandwidthIP线路时为null，详见`bandwidthPrices`。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // BandwidthPrices 各流量方向的带宽价格明细。
    // PathBasedBandwidthIP线路返回多项；其他线路返回单项（trafficType=ALL）。
    BandwidthPrices []*BandwidthPriceResponseItem `json:"bandwidthPrices,omitempty"`

    // RemoteBandwidthPrice Remote IPT的带宽价格。
    // EIP未开启Remote IPT时为null。
    RemoteBandwidthPrice *PriceItem `json:"remoteBandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *EipPreviousPrices `json:"previousPrices,omitempty"`

}

// InquiryPriceChangeEipInternetChargeTypeRequest 
type InquiryPriceChangeEipInternetChargeTypeRequest struct {
    *common.BaseRequest

    // EipId 要操作的公网弹性IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // InternetChargeType 要变更的目标网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 带宽限速。
    // 单位：Mbps。
    // 网络计费方式为按带宽计费（`ByBandwidth`）时需指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // FlowPackage 流量包大小。
    // 单位：TB。
    // 网络计费方式为流量包计费（`ByTrafficPackage`）时需指定。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

    // ClusterId 共享带宽包ID。
    // 网络计费方式为共享带宽包计费（`BandwidthCluster`）时需指定。
    ClusterId *string `json:"clusterId,omitempty"`

}

type InquiryPriceChangeEipInternetChargeTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceChangeEipInternetChargeTypeResponseParams `json:"response,omitempty"`

}

// InquiryPriceChangeEipInternetChargeTypeResponseParams 
type InquiryPriceChangeEipInternetChargeTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EipPrice 公网弹性IP的保留价格。
    // 通过CIDR创建的IP保留价格为null。
    EipPrice *PriceItem `json:"eipPrice,omitempty"`

    // BandwidthPrice 公网弹性IP的带宽价格。
    // PathBasedBandwidthIP线路时为null，详见`bandwidthPrices`。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // BandwidthPrices 各流量方向的带宽价格明细。
    // PathBasedBandwidthIP线路返回多项；其他线路返回单项（trafficType=ALL）。
    BandwidthPrices []*BandwidthPriceResponseItem `json:"bandwidthPrices,omitempty"`

    // RemoteBandwidthPrice Remote IPT的带宽价格。
    // EIP未开启Remote IPT时为null。
    RemoteBandwidthPrice *PriceItem `json:"remoteBandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *EipPreviousPrices `json:"previousPrices,omitempty"`

}

// ModifyEipTrafficPackageRequest 
type ModifyEipTrafficPackageRequest struct {
    *common.BaseRequest

    // EipId EIP唯一标识ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // TrafficPackageSize 流量包大小，单位TB。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

}

type ModifyEipTrafficPackageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyEipBlockThresholdRequest 
type ModifyEipBlockThresholdRequest struct {
    *common.BaseRequest

    // EipId 修改封堵阈值的EIP ID。
    // EIP状态须为已绑定（`BINDED`）或未绑定（`UNBIND`）。
    // 网段（IP块）类型的EIP，阈值作用于段内每个IP，段内某个IP被封堵不影响段内其他IP。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // Enable 是否启用自定义封堵阈值。
    // 传`false`时删除已有的自定义阈值，恢复为系统默认阈值，此时无需传递四项阈值。
    Enable *bool `json:"enable,omitempty"`

    // Bps 带宽封堵阈值，单位Mbps。
    // 上限由配额`ZEC_EIP_Block_threshold_bps_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 报文速率封堵阈值，单位kpps。
    // 上限由配额`ZEC_EIP_Block_threshold_pps_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    Pps *int64 `json:"pps,omitempty"`

    // InCps 入向连接速率封堵阈值，单位kcps。
    // 上限由配额`ZEC_EIP_Block_threshold_cps_in_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    InCps *int64 `json:"inCps,omitempty"`

    // OutCps 出向连接速率封堵阈值，单位kcps。
    // 上限由配额`ZEC_EIP_Block_threshold_cps_out_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    OutCps *int64 `json:"outCps,omitempty"`

}

type ModifyEipBlockThresholdResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeEipConcurrentConnsMonitorDataRequest 
type DescribeEipConcurrentConnsMonitorDataRequest struct {
    *common.BaseRequest

    // EipId EIP唯一标识ID。
    // 网络类型为PathBasedBandwidthIP的EIP不支持查询此指标，返回错误。
    // 与 instanceId 二选一。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // InstanceId 实例ID。
    // 查询该实例绑定的所有IPv4 EIP的聚合数据（不含IPv6，且排除PathBasedBandwidthIP类型）。
    // 与 eipId 二选一。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // MetricType 并发连接数监控指标类型。
    MetricType *string `json:"metricType,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Step 查询数据点间隔。
    // 单位为分钟。
    // 支持参数：1,5,15,60,360,1440,10080。
    // 取值为1时，查询时间跨度不能超过6小时。
    Step *int `json:"step,omitempty"`

}

type DescribeEipConcurrentConnsMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipConcurrentConnsMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeEipConcurrentConnsMonitorDataResponseParams 
type DescribeEipConcurrentConnsMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // MaxValue 数据点的最大值。
    MaxValue *float64 `json:"maxValue,omitempty"`

    // MinValue 数据点的最小值。
    MinValue *float64 `json:"minValue,omitempty"`

    // AvgValue 数据点的平均值。
    AvgValue *float64 `json:"avgValue,omitempty"`

    // DataList 监控数据集合。
    DataList []*MetricValue `json:"dataList,omitempty"`

}

// DescribeEipNewConnsMonitorDataRequest 
type DescribeEipNewConnsMonitorDataRequest struct {
    *common.BaseRequest

    // EipId EIP唯一标识ID。
    // 网络类型为PathBasedBandwidthIP的EIP不支持查询此指标，返回错误。
    // 与 instanceId 二选一。
    EipId *string `json:"eipId,omitempty"`

    // InstanceId 实例ID。
    // 查询该实例绑定的所有IPv4 EIP的聚合数据（不含IPv6，且排除PathBasedBandwidthIP类型）。
    // 与 eipId 二选一。
    InstanceId *string `json:"instanceId,omitempty"`

    // MetricType 新建连接数监控指标类型。
    MetricType *string `json:"metricType,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Step 查询数据点间隔。
    // 单位为分钟。
    // 支持参数：1,5,15,60,360,1440,10080。
    // 取值为1时，查询时间跨度不能超过6小时。
    Step *int `json:"step,omitempty"`

}

type DescribeEipNewConnsMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeEipNewConnsMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeEipNewConnsMonitorDataResponseParams 
type DescribeEipNewConnsMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // AllMaxValue All（入+出之和）数据点的最大值。
    AllMaxValue *float64 `json:"allMaxValue,omitempty"`

    // AllMinValue All（入+出之和）数据点的最小值。
    AllMinValue *float64 `json:"allMinValue,omitempty"`

    // AllAvgValue All（入+出之和）数据点的平均值。
    AllAvgValue *float64 `json:"allAvgValue,omitempty"`

    // InMaxValue In（入方向）数据点的最大值。
    InMaxValue *float64 `json:"inMaxValue,omitempty"`

    // InMinValue In（入方向）数据点的最小值。
    InMinValue *float64 `json:"inMinValue,omitempty"`

    // InAvgValue In（入方向）数据点的平均值。
    InAvgValue *float64 `json:"inAvgValue,omitempty"`

    // OutMaxValue Out（出方向）数据点的最大值。
    OutMaxValue *float64 `json:"outMaxValue,omitempty"`

    // OutMinValue Out（出方向）数据点的最小值。
    OutMinValue *float64 `json:"outMinValue,omitempty"`

    // OutAvgValue Out（出方向）数据点的平均值。
    OutAvgValue *float64 `json:"outAvgValue,omitempty"`

    // DataList 监控数据集合。
    DataList []*NewConnsValue `json:"dataList,omitempty"`

}

// NewConnsValue 描述新建连接数（CPS）监控指标的数据值。
type NewConnsValue struct {

    // Time 数据点时间。
    Time *string `json:"time,omitempty"`

    // AllValue All（入+出之和）的值。
    // 如果该值为null,表示取不到相应的值。
    AllValue *float64 `json:"allValue,omitempty"`

    // InValue In（入方向）的值。
    // 如果该值为null,表示取不到相应的值。
    InValue *float64 `json:"inValue,omitempty"`

    // OutValue Out（出方向）的值。
    // 如果该值为null,表示取不到相应的值。
    OutValue *float64 `json:"outValue,omitempty"`

}

// ModifyEipsBlockThresholdRequest 
type ModifyEipsBlockThresholdRequest struct {
    *common.BaseRequest

    // EipIds 修改封堵阈值的EIP ID列表，所有EIP使用同一组阈值。
    // EIP状态须为已绑定（`BINDED`）或未绑定（`UNBIND`）。
    // 网段（IP块）类型的EIP，阈值作用于段内每个IP。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // Enable 是否启用自定义封堵阈值。
    // 传`false`时删除已有的自定义阈值，恢复为系统默认阈值，此时无需传递四项阈值。
    Enable *bool `json:"enable,omitempty"`

    // Bps 带宽封堵阈值，单位Mbps。
    // 上限由配额`ZEC_EIP_Block_threshold_bps_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    Bps *int64 `json:"bps,omitempty"`

    // Pps 报文速率封堵阈值，单位kpps。
    // 上限由配额`ZEC_EIP_Block_threshold_pps_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    Pps *int64 `json:"pps,omitempty"`

    // InCps 入向连接速率封堵阈值，单位kcps。
    // 上限由配额`ZEC_EIP_Block_threshold_cps_in_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    InCps *int64 `json:"inCps,omitempty"`

    // OutCps 出向连接速率封堵阈值，单位kcps。
    // 上限由配额`ZEC_EIP_Block_threshold_cps_out_cap`控制。
    // 启用自定义阈值时，四项阈值至少传一项；未传的项保持原值不变。
    OutCps *int64 `json:"outCps,omitempty"`

}

type ModifyEipsBlockThresholdResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ModifyEipsBlockThresholdResponseParams `json:"response,omitempty"`

}

// ModifyEipsBlockThresholdResponseParams 
type ModifyEipsBlockThresholdResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedEips 修改失败的EIP详情列表。
    // 若全部成功则为空。
    FailedEips []*ModifyEipsBlockThresholdFailedItem `json:"failedEips,omitempty"`

}

// ModifyEipsBlockThresholdFailedItem 批量修改弹性公网IP封堵阈值中单个失败项的详情。
type ModifyEipsBlockThresholdFailedItem struct {

    // EipId 修改失败的EIP ID。
    EipId *string `json:"eipId,omitempty"`

    // ErrorCode 错误码。
    ErrorCode *string `json:"errorCode,omitempty"`

    // ErrorMsg 错误消息。
    ErrorMsg *string `json:"errorMsg,omitempty"`

}

// DescribeRoutesRequest 
type DescribeRoutesRequest struct {
    *common.BaseRequest

    // RouteIds 根据路由ID过滤。
    // 最多同时传入100个ID。
    RouteIds []string `json:"routeIds,omitempty"`

    // VpcId 根据路由关联的VPC ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // IpVersion 根据IP类型过滤。
    // 支持`IPv4`和`IPv6`两种类型。
    IpVersion *string `json:"ipVersion,omitempty"`

    // RouteType 根据路由类型过滤。
    RouteType *string `json:"routeType,omitempty"`

    // Name 根据名称类型过滤。
    // 该字段支持模糊搜索。
    Name *string `json:"name,omitempty"`

    // DestinationCidrBlock 根据Ipv4或IPv6的目标网段过滤。
    // 例如：10.0.1.0/24。
    DestinationCidrBlock *string `json:"destinationCidrBlock,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeRoutesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeRoutesResponseParams `json:"response,omitempty"`

}

// DescribeRoutesResponseParams 
type DescribeRoutesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 路由列表数据。
    DataSet []*RouteInfo `json:"dataSet,omitempty"`

}

// RouteInfo 描述路由的相关信息。
type RouteInfo struct {

    // RouteId 路由ID。
    RouteId *string `json:"routeId,omitempty"`

    // Name 路由的名称。
    Name *string `json:"name,omitempty"`

    // VpcId 路由关联的VPC的ID。
    VpcId *string `json:"vpcId,omitempty"`

    // VpcName 路由关联的VPC的名称。
    VpcName *string `json:"vpcName,omitempty"`

    // IpVersion IP类型。
    // 支持`IPv4`和`IPv6`两种类型。
    IpVersion *string `json:"ipVersion,omitempty"`

    // Type 路由类型。
    Type *string `json:"type,omitempty"`

    // SourceCidrBlock 源IP地址。
    // 仅当路由类型为`RouteTypePolicy`（策略路由）时有值。
    SourceCidrBlock *string `json:"sourceCidrBlock,omitempty"`

    // DestinationCidrBlock IPv4或IPv6的目标网段。
    // 例如：10.0.1.0/24。
    DestinationCidrBlock *string `json:"destinationCidrBlock,omitempty"`

    // CidrBlock IPv4或IPv6的目标网段。
    // 例如：10.0.1.0/24。
    // 该字段已废弃，请使用`destinationCidrBlock`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Priority 路由优先级。
    Priority *int `json:"priority,omitempty"`

    // NextHopId 下一跳资源ID。
    NextHopId *string `json:"nextHopId,omitempty"`

    // NextHopName 下一跳资源名称。
    NextHopName *string `json:"nextHopName,omitempty"`

    // NextHopType 下一跳的类型。
    NextHopType *string `json:"nextHopType,omitempty"`

    // CreateTime 路由的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// CreateRouteRequest 
type CreateRouteRequest struct {
    *common.BaseRequest

    // VpcId VPC的ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // IpVersion IP类型。
    // 支持`IPv4`和`IPv6`两种类型。
    IpVersion *string `json:"ipVersion,omitempty"`

    // RouteType 路由类型。
    RouteType *string `json:"routeType,omitempty"`

    // SourceCidrBlock 源IP地址CIDR。
    // 路由类型为`RouteTypePolicy`（策略路由）时需要指定。
    SourceCidrBlock *string `json:"sourceCidrBlock,omitempty"`

    // DestinationCidrBlock IPv4或IPv6的目标网段。
    // 例如：10.0.1.0/24。
    DestinationCidrBlock *string `json:"destinationCidrBlock,omitempty"`

    // CidrBlock IPv4或IPv6的目标网段。
    // 例如：10.0.1.0/24。
    // 该字段已废弃，请使用`destinationCidrBlock`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Priority 路由优先级。
    // 数值越小，优先级越高。
    Priority *int `json:"priority,omitempty"`

    // NextHopId 下一跳资源ID。
    // 目前只支持网卡ID。
    NextHopId *string `json:"nextHopId,omitempty"`

    // NextHotId 下一跳资源ID。
    // 目前只支持网卡ID。
    // 该字段已废弃，请使用`nextHopId`。
    NextHotId *string `json:"nextHotId,omitempty"`

    // Name 路由名称。
    // 名称长度为2到63个字符，仅支持字母、数字、连字符（-）、下划线（_）、斜杠（/）和英文句点（.），且开头和结尾必须是字母或数字。
    Name *string `json:"name,omitempty"`

}

type CreateRouteResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateRouteResponseParams `json:"response,omitempty"`

}

// CreateRouteResponseParams 
type CreateRouteResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RouteId 创建的路由ID。
    RouteId *string `json:"routeId,omitempty"`

}

// ModifyRouteAttributeRequest 
type ModifyRouteAttributeRequest struct {
    *common.BaseRequest

    // RouteId 路由ID。
    // 可通过调用 **DescribeRoutes** 获取。
    RouteId *string `json:"routeId,omitempty"`

    // Name 路由名称。
    // 名称长度为2到63个字符，仅支持字母、数字、连字符（-）、下划线（_）、斜杠（/）和英文句点（.），且开头和结尾必须是字母或数字。
    Name *string `json:"name,omitempty"`

}

type ModifyRouteAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteRouteRequest 
type DeleteRouteRequest struct {
    *common.BaseRequest

    // RouteId 路由ID。
    // 可通过调用 **DescribeRoutes** 获取。
    RouteId *string `json:"routeId,omitempty"`

}

type DeleteRouteResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DescribeCrossRegionBandwidthRegionsRequest struct {
    *common.BaseRequest

}

type DescribeCrossRegionBandwidthRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCrossRegionBandwidthRegionsResponseParams `json:"response,omitempty"`

}

// DescribeCrossRegionBandwidthRegionsResponseParams 
type DescribeCrossRegionBandwidthRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 支持售卖VPC跨区域带宽的节点ID集合。
    RegionIds []string `json:"regionIds,omitempty"`

}

// InquiryPriceCreateCrossRegionBandwidthRequest 
type InquiryPriceCreateCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // InternetChargeType 网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // MarketingInfo 市场营销的相关选项。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

    // RegionA 其中一端的区域连接点（A）。
    RegionA *string `json:"regionA,omitempty"`

    // RegionZ 另一端的区域连接点（Z）。
    RegionZ *string `json:"regionZ,omitempty"`

    // Bandwidth 带宽|保底带宽。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type InquiryPriceCreateCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateCrossRegionBandwidthResponseParams `json:"response,omitempty"`

}

// InquiryPriceCreateCrossRegionBandwidthResponseParams 
type InquiryPriceCreateCrossRegionBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CrossRegionBandwidthPrice VPC跨区域带宽的价格。
    CrossRegionBandwidthPrice *PriceItem `json:"crossRegionBandwidthPrice,omitempty"`

}

// CreateCrossRegionBandwidthRequest 
type CreateCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // VpcId 创建VPC跨区域带宽所在的VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // InternetChargeType 网络计费类型。
    // 只支持`ByBandwidth`（固定带宽计费）和`ByInstanceBandwidth95`（单实例95计费）两种取值。
    // 当取值为`ByInstanceBandwidth95`时，突发带宽`bandwidthCap`为必填。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // CrossRegionBandwidthName VPC跨区域带宽的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    CrossRegionBandwidthName *string `json:"crossRegionBandwidthName,omitempty"`

    // MarketingInfo 市场营销的相关选项。
    MarketingInfo *MarketingInfo `json:"marketingInfo,omitempty"`

    // RegionA 其中一端的区域连接点（A）。
    RegionA *string `json:"regionA,omitempty"`

    // RegionZ 另一端的区域连接点（Z）。
    RegionZ *string `json:"regionZ,omitempty"`

    // Bandwidth 带宽|保底带宽。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // BandwidthCap 突发带宽。
    // 单位：Mbps。
    // 当且仅当internetChargeType为`ByInstanceBandwidth95`时此字段必填。
    BandwidthCap *int `json:"bandwidthCap,omitempty"`

}

type CreateCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateCrossRegionBandwidthResponseParams `json:"response,omitempty"`

}

// CreateCrossRegionBandwidthResponseParams 
type CreateCrossRegionBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 下单编号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // CrossRegionBandwidthId VPC跨区域带宽唯一ID。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

}

// DescribeCrossRegionBandwidthRequest 
type DescribeCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthIds 按照唯一ID过滤。
    CrossRegionBandwidthIds []string `json:"crossRegionBandwidthIds,omitempty"`

    // CrossRegionBandwidthName 按照显示名称过滤，该字段支持模糊匹配。
    CrossRegionBandwidthName *string `json:"crossRegionBandwidthName,omitempty"`

    // VpcId 按照所属的VPC的ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // RegionA 按照其中一端的区域连接点（A）过滤。
    RegionA *string `json:"regionA,omitempty"`

    // RegionZ 按照另一端的区域连接点（Z）过滤。
    RegionZ *string `json:"regionZ,omitempty"`

    // Status 按照状态过滤。
    Status *string `json:"status,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type DescribeCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCrossRegionBandwidthResponseParams `json:"response,omitempty"`

}

// DescribeCrossRegionBandwidthResponseParams 
type DescribeCrossRegionBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 匹配筛选条件的VPC跨区域带宽的总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回分页的VPC跨区域带宽的集合数据。
    DataSet []*CrossRegionBandwidthInfo `json:"dataSet,omitempty"`

}

// CrossRegionBandwidthInfo 描述VPC跨区域带宽的基本信息。
type CrossRegionBandwidthInfo struct {

    // CrossRegionBandwidthId VPC跨区域带宽的唯一ID。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

    // CrossRegionBandwidthName VPC跨区域带宽的名称。
    CrossRegionBandwidthName *string `json:"crossRegionBandwidthName,omitempty"`

    // Status VPC跨区域带宽的状态。
    Status *string `json:"status,omitempty"`

    // VpcId VPC跨区域带宽所属的VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

    // RegionA VPC跨区域带宽的其中一端的区域连接点（A）。
    RegionA *string `json:"regionA,omitempty"`

    // RegionZ VPC跨区域带宽的另一端的区域连接点（Z）。
    RegionZ *string `json:"regionZ,omitempty"`

    // Bandwidth VPC跨区域带宽的带宽|保底带宽。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // BandwidthCap VPC跨区域带宽的突发带宽。
    // 该字段可能为null。
    BandwidthCap *int `json:"bandwidthCap,omitempty"`

    // CreateTime VPC跨区域带宽的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // InternetChargeType VPC跨区域带宽的网络模型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // ExpiredTime VPC跨区域带宽的到期时间。
    // 该字段可能为null。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // ResourceGroupId VPC跨区域带宽的所属的资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName VPC跨区域带宽的所属资源组的名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

}

// InquiryPriceModifyCrossRegionBandwidthRequest 
type InquiryPriceModifyCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthId 要修改的VPC跨区域带宽ID。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

    // Bandwidth 带宽|保底带宽。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type InquiryPriceModifyCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyCrossRegionBandwidthResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyCrossRegionBandwidthResponseParams 
type InquiryPriceModifyCrossRegionBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // CrossRegionBandwidthPrice VPC跨区域带宽的价格。
    CrossRegionBandwidthPrice *PriceItem `json:"crossRegionBandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *CrossRegionBandwidthPreviousPrices `json:"previousPrices,omitempty"`

}

// CrossRegionBandwidthPreviousPrices 变更前各计费项当前生效的价格。
type CrossRegionBandwidthPreviousPrices struct {

    // CrossRegionBandwidthPrice 变更前VPC跨区域带宽的价格。
    CrossRegionBandwidthPrice *PriceItem `json:"crossRegionBandwidthPrice,omitempty"`

}

// ModifyCrossRegionBandwidthAttributeRequest 
type ModifyCrossRegionBandwidthAttributeRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthIds 要修改的VPC跨区域带宽ID集合。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthIds []string `json:"crossRegionBandwidthIds,omitempty"`

    // CrossRegionBandwidthName VPC跨区域带宽的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    CrossRegionBandwidthName *string `json:"crossRegionBandwidthName,omitempty"`

}

type ModifyCrossRegionBandwidthAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyCrossRegionBandwidthRequest 
type ModifyCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthId 要调整的VPC跨区域带宽ID。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

    // Bandwidth 带宽|保底带宽。
    // 单位：Mbps。
    // 计费类型为`ByBandwidth`时必须与原带宽不同；计费类型为`ByInstanceBandwidth95`时，本参数与`bandwidthCap`至少修改其中之一。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // BandwidthCap 突发带宽。
    // 单位：Mbps。
    // 仅计费类型为`ByInstanceBandwidth95`时有效，不指定时保持不变。
    BandwidthCap *int `json:"bandwidthCap,omitempty"`

}

type ModifyCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteCrossRegionBandwidthRequest 
type DeleteCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthId 要删除的VPC跨区域带宽ID。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

}

type DeleteCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewCrossRegionBandwidthRequest 
type RenewCrossRegionBandwidthRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthId 要恢复的VPC跨区域带宽ID。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

}

type RenewCrossRegionBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeCrossRegionBandwidthMonitorDataRequest 
type DescribeCrossRegionBandwidthMonitorDataRequest struct {
    *common.BaseRequest

    // CrossRegionBandwidthId 要查询的VPC跨区域带宽ID。
    // 可通过调用 **DescribeCrossRegionBandwidth** 获取。
    CrossRegionBandwidthId *string `json:"crossRegionBandwidthId,omitempty"`

    // MetricType VPC跨区域带宽监控指标类型。
    MetricType *string `json:"metricType,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

}

type DescribeCrossRegionBandwidthMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeCrossRegionBandwidthMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeCrossRegionBandwidthMonitorDataResponseParams 
type DescribeCrossRegionBandwidthMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // InMaxValue 入方向最大值。
    InMaxValue *float64 `json:"inMaxValue,omitempty"`

    // InAvgValue 入方向平均值。
    InAvgValue *float64 `json:"inAvgValue,omitempty"`

    // InMinValue 入方向最小值。
    InMinValue *float64 `json:"inMinValue,omitempty"`

    // InTotalValue 入方向总和值。
    InTotalValue *float64 `json:"inTotalValue,omitempty"`

    // OutMaxValue 出方向最大值。
    OutMaxValue *float64 `json:"outMaxValue,omitempty"`

    // OutAvgValue 出方向平均值。
    OutAvgValue *float64 `json:"outAvgValue,omitempty"`

    // OutMinValue 出方向最小值。
    OutMinValue *float64 `json:"outMinValue,omitempty"`

    // OutTotalValue 出方向总和值。
    OutTotalValue *float64 `json:"outTotalValue,omitempty"`

    // LoseInMaxValue 入方向丢弃量最大值。
    LoseInMaxValue *float64 `json:"loseInMaxValue,omitempty"`

    // LoseInMinValue 入方向丢弃量最小值。
    LoseInMinValue *float64 `json:"loseInMinValue,omitempty"`

    // LoseInTotalValue 入方向丢弃量总和值。
    LoseInTotalValue *float64 `json:"loseInTotalValue,omitempty"`

    // LoseOutMaxValue 出方向丢弃量最大值。
    LoseOutMaxValue *float64 `json:"loseOutMaxValue,omitempty"`

    // LoseOutMinValue 出方向丢弃量最小值。
    LoseOutMinValue *float64 `json:"loseOutMinValue,omitempty"`

    // LoseOutTotalValue 出方向丢弃量总和值。
    LoseOutTotalValue *float64 `json:"loseOutTotalValue,omitempty"`

    // DataList 监控数据集合。
    DataList []*CrossRegionBandwidthMetricValue `json:"dataList,omitempty"`

}

// CrossRegionBandwidthMetricValue 描述VPC跨区域带宽的监控指标数据。
type CrossRegionBandwidthMetricValue struct {

    // Time 数据点时间。
    Time *string `json:"time,omitempty"`

    // InValue 入方向值。
    InValue *float64 `json:"inValue,omitempty"`

    // LoseInValue 入方向丢弃值。
    LoseInValue *float64 `json:"loseInValue,omitempty"`

    // OutValue 出方向值。
    OutValue *float64 `json:"outValue,omitempty"`

    // LoseOutValue 出方向丢弃值。
    LoseOutValue *float64 `json:"loseOutValue,omitempty"`

}

// DescribeDhcpOptionsSetsRequest 
type DescribeDhcpOptionsSetsRequest struct {
    *common.BaseRequest

    // DhcpOptionsSetIds DHCP选项集的ID。
    // 最多支持输入20个DHCP选项集的ID。
    DhcpOptionsSetIds []string `json:"dhcpOptionsSetIds,omitempty"`

    // DhcpOptionsSetName DHCP选项集的名称。
    // 该字段支持模糊搜索。
    DhcpOptionsSetName *string `json:"dhcpOptionsSetName,omitempty"`

    // SubnetId 关联的子网ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // PageSize 返回的分页大小，默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeDhcpOptionsSetsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDhcpOptionsSetsResponseParams `json:"response,omitempty"`

}

// DescribeDhcpOptionsSetsResponseParams 
type DescribeDhcpOptionsSetsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet DHCP选项集列表的数据。
    DataSet []*DhcpOptionsSet `json:"dataSet,omitempty"`

}

// DhcpOptionsSet 描述DHCP选项集的信息。
type DhcpOptionsSet struct {

    // DhcpOptionsSetId DHCP选项集ID。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // DhcpOptionsSetName DHCP选项集的名称。
    // 长度为1～64个字符。
    DhcpOptionsSetName *string `json:"dhcpOptionsSetName,omitempty"`

    // DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv4，DNS服务器IP之间用半角逗号（,）隔开。
    DomainNameServers *string `json:"domainNameServers,omitempty"`

    // Ipv6DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv6，DNS服务器IP之间用半角逗号（,）隔开。
    Ipv6DomainNameServers *string `json:"ipv6DomainNameServers,omitempty"`

    // LeaseTime IPv4 DHCP选项集的租赁时间。
    // 单位：h。
    LeaseTime *string `json:"leaseTime,omitempty"`

    // Ipv6LeaseTime IPv6 DHCP选项集的租赁时间。
    // 单位：h。
    Ipv6LeaseTime *string `json:"ipv6LeaseTime,omitempty"`

    // CreateTime 创建时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    CreateTime *string `json:"createTime,omitempty"`

    // Description DHCP选项集 描述信息。
    Description *string `json:"description,omitempty"`

    // ResourceGroupId 实例所属的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 实例所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Tags 实例关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// CreateDhcpOptionsSetRequest 
type CreateDhcpOptionsSetRequest struct {
    *common.BaseRequest

    // DhcpOptionsSetName DHCP选项集的名称。
    // 长度为1～64个字符。
    DhcpOptionsSetName *string `json:"dhcpOptionsSetName,omitempty"`

    // DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv4，DNS服务器IP之间用半角逗号（,）隔开。
    DomainNameServers *string `json:"domainNameServers,omitempty"`

    // Ipv6DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv6，DNS服务器IP之间用半角逗号（,）隔开。
    Ipv6DomainNameServers *string `json:"ipv6DomainNameServers,omitempty"`

    // LeaseTime IPv4 DHCP选项集的租赁时间。
    // 单位：h。
    // 取值范围：**24~1176**，**87600~175200**。
    LeaseTime *string `json:"leaseTime,omitempty"`

    // Ipv6LeaseTime IPv6 DHCP选项集的租赁时间。
    // 单位：h。
    // 取值范围：**24~1176**，**87600~175200**。
    Ipv6LeaseTime *string `json:"ipv6LeaseTime,omitempty"`

    // Tags 创建DHCP选项集时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // ResourceGroupId 资源组ID。
    // 如果不指定，则会创建在默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Description DHCP选项集 描述信息。
    // 最长不超过255个字符。
    Description *string `json:"description,omitempty"`

}

type CreateDhcpOptionsSetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateDhcpOptionsSetResponseParams `json:"response,omitempty"`

}

// CreateDhcpOptionsSetResponseParams 
type CreateDhcpOptionsSetResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DhcpOptionsSetId DHCP选项集ID。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

}

// ModifyDhcpOptionsSetAttributesRequest 
type ModifyDhcpOptionsSetAttributesRequest struct {
    *common.BaseRequest

    // DhcpOptionsSetId DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // DhcpOptionsSetName DHCP选项集的名称。
    // 长度为1～64个字符。
    DhcpOptionsSetName *string `json:"dhcpOptionsSetName,omitempty"`

    // DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv4，DNS服务器IP之间用半角逗号（,）隔开。
    DomainNameServers *string `json:"domainNameServers,omitempty"`

    // Ipv6DomainNameServers DNS服务器IP。
    // 最多传入4个DNS服务器Ipv6，DNS服务器IP之间用半角逗号（,）隔开。
    Ipv6DomainNameServers *string `json:"ipv6DomainNameServers,omitempty"`

    // LeaseTime IPv4 DHCP选项集的租赁时间。
    // 单位：h。
    // 取值范围：**24~1176**，**87600~175200**。
    LeaseTime *string `json:"leaseTime,omitempty"`

    // Ipv6LeaseTime IPv6 DHCP选项集的租赁时间。
    // 单位：h。
    // 取值范围：**24~1176**，**87600~175200**。
    Ipv6LeaseTime *string `json:"ipv6LeaseTime,omitempty"`

    // Description DHCP选项集 描述信息。
    // 最长不超过255个字符。
    Description *string `json:"description,omitempty"`

}

type ModifyDhcpOptionsSetAttributesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AttachDhcpOptionsSetToSubnetRequest 
type AttachDhcpOptionsSetToSubnetRequest struct {
    *common.BaseRequest

    // DhcpOptionsSetId DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // SubnetIds 要与DHCP选项集关联的子网ID集合。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

type AttachDhcpOptionsSetToSubnetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AttachDhcpOptionsSetToSubnetResponseParams `json:"response,omitempty"`

}

// AttachDhcpOptionsSetToSubnetResponseParams 
type AttachDhcpOptionsSetToSubnetResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedSubnetIds 操作失败的subnet ID集合。
    FailedSubnetIds []string `json:"failedSubnetIds,omitempty"`

}

// DetachDhcpOptionsSetFromSubnetRequest 
type DetachDhcpOptionsSetFromSubnetRequest struct {
    *common.BaseRequest

    // SubnetIds 要与DHCP选项集取消关联的子网ID集合。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

type DetachDhcpOptionsSetFromSubnetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DetachDhcpOptionsSetFromSubnetResponseParams `json:"response,omitempty"`

}

// DetachDhcpOptionsSetFromSubnetResponseParams 
type DetachDhcpOptionsSetFromSubnetResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedSubnetIds 操作失败的subnet ID集合。
    FailedSubnetIds []string `json:"failedSubnetIds,omitempty"`

}

// DeleteDhcpOptionsSetRequest 
type DeleteDhcpOptionsSetRequest struct {
    *common.BaseRequest

    // DhcpOptionsSetId DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

}

type DeleteDhcpOptionsSetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateBorderGatewayRequest 
type CreateBorderGatewayRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // Label 名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Label *string `json:"label,omitempty"`

    // Asn ASN号。
    Asn *int `json:"asn,omitempty"`

    // RoutingMode 路由级别。
    RoutingMode *string `json:"routingMode,omitempty"`

    // AdvertisedSubnet 子网宣告控制。
    AdvertisedSubnet *string `json:"advertisedSubnet,omitempty"`

    // AdvertisedSubnetIds 要宣告的子网ID集合。
    // 仅当`advertisedSubnet`取值为`PART`时该字段生效。
    // 可通过调用 **DescribeSubnets** 获取。
    AdvertisedSubnetIds []string `json:"advertisedSubnetIds,omitempty"`

    // AdvertisedCidrs IPv4 Cidr集合。
    AdvertisedCidrs []string `json:"advertisedCidrs,omitempty"`

    // AdvertisedRouteIds 自定义路由ID集合。
    AdvertisedRouteIds []string `json:"advertisedRouteIds,omitempty"`

    // InterConnectCidr 互联IP网段。
    // 仅支持169.254.x.x/27，留空则自动分配。
    InterConnectCidr *string `json:"interConnectCidr,omitempty"`

}

type CreateBorderGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateBorderGatewayResponseParams `json:"response,omitempty"`

}

// CreateBorderGatewayResponseParams 
type CreateBorderGatewayResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ZbgId 边界网关的ID。
    ZbgId *string `json:"zbgId,omitempty"`

}

// DescribeBorderGatewaysRequest 
type DescribeBorderGatewaysRequest struct {
    *common.BaseRequest

    // ZbgIds 根据边界网关ID列表过滤。
    ZbgIds []string `json:"zbgIds,omitempty"`

    // Name 根据网关名称过滤。
    // 支持模糊搜索。
    Name *string `json:"name,omitempty"`

    // RegionId 根据边界网关所在的节点过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 根据边界网关所属的VPC ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeBorderGatewaysResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeBorderGatewaysResponseParams `json:"response,omitempty"`

}

// DescribeBorderGatewaysResponseParams 
type DescribeBorderGatewaysResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 边界网关的列表数据。
    DataSet []*ZbgInfo `json:"dataSet,omitempty"`

}

// ZbgInfo 描述边界网关的基本信息。
type ZbgInfo struct {

    // ZbgId 边界网关ID。
    ZbgId *string `json:"zbgId,omitempty"`

    // Name 边界网关名称。
    Name *string `json:"name,omitempty"`

    // VpcId VPC的ID。
    VpcId *string `json:"vpcId,omitempty"`

    // RegionId 节点的ID。
    RegionId *string `json:"regionId,omitempty"`

    // Asn ASN号。
    Asn *int `json:"asn,omitempty"`

    // InterConnectCidr 互联IP地址段。
    InterConnectCidr *string `json:"interConnectCidr,omitempty"`

    // InterconnectCidrEditable 互联IP网段当前是否允许修改，已加入Cloud Router时为false。
    InterconnectCidrEditable *bool `json:"interconnectCidrEditable,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // CloudRouterIds 关联的三层网络ID集合。
    CloudRouterIds []string `json:"cloudRouterIds,omitempty"`

    // RoutingMode 路由模式。
    RoutingMode *string `json:"routingMode,omitempty"`

    // NatId NAT的ID。
    NatId *string `json:"natId,omitempty"`

    // AdvertisedSubnet 子网控制。
    AdvertisedSubnet *string `json:"advertisedSubnet,omitempty"`

    // AdvertisedSubnetIds 子网ID集合。
    AdvertisedSubnetIds []string `json:"advertisedSubnetIds,omitempty"`

    // AdvertisedCidrs IPv4 Cidr集合。
    AdvertisedCidrs []string `json:"advertisedCidrs,omitempty"`

    // AdvertisedRouteIds 自定义路由集合。
    AdvertisedRouteIds []string `json:"advertisedRouteIds,omitempty"`

}

// ModifyBorderGatewayAsnRequest 
type ModifyBorderGatewayAsnRequest struct {
    *common.BaseRequest

    // ZbgId 要修改的边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

    // Asn ASN。
    Asn *int `json:"asn,omitempty"`

}

type ModifyBorderGatewayAsnResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyBorderGatewaysAttributeRequest 
type ModifyBorderGatewaysAttributeRequest struct {
    *common.BaseRequest

    // ZbgIds 边界网关的ID列表。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgIds []string `json:"zbgIds,omitempty"`

    // Name 边界网关的名称。
    Name *string `json:"name,omitempty"`

    // RoutingMode 路由级别。
    RoutingMode *string `json:"routingMode,omitempty"`

    // AdvertisedSubnet 子网控制。
    AdvertisedSubnet *string `json:"advertisedSubnet,omitempty"`

    // AdvertisedSubnetIds 要宣告的子网ID集合。
    // 仅当`advertisedSubnet`取值为`PART`时该字段生效。
    // 可通过调用 **DescribeSubnets** 获取。
    AdvertisedSubnetIds []string `json:"advertisedSubnetIds,omitempty"`

    // AdvertisedCidrs IPv4 Cidr集合。
    AdvertisedCidrs []string `json:"advertisedCidrs,omitempty"`

    // Asn 边界网关的ASN。
    Asn *int `json:"asn,omitempty"`

}

type ModifyBorderGatewaysAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeAvailableNatsRequest 
type DescribeAvailableNatsRequest struct {
    *common.BaseRequest

    // ZbgId 要查询需要绑定的边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

}

type DescribeAvailableNatsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAvailableNatsResponseParams `json:"response,omitempty"`

}

// DescribeAvailableNatsResponseParams 
type DescribeAvailableNatsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NatIds 可以绑定边界网关的NAT ID集合。
    NatIds []string `json:"natIds,omitempty"`

}

// AssignBorderGatewayRequest 
type AssignBorderGatewayRequest struct {
    *common.BaseRequest

    // ZbgId 边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

    // NatId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatId *string `json:"natId,omitempty"`

}

type AssignBorderGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnassignBorderGatewayRequest 
type UnassignBorderGatewayRequest struct {
    *common.BaseRequest

    // ZbgId 要解绑NAT的边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

}

type UnassignBorderGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssignBorderGatewayRouteRequest 
type AssignBorderGatewayRouteRequest struct {
    *common.BaseRequest

    // ZbgId 边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

    // AdvertisedRouteIds 自定义路由ID集合。
    AdvertisedRouteIds []string `json:"advertisedRouteIds,omitempty"`

}

type AssignBorderGatewayRouteResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnassignBorderGatewayRouteRequest 
type UnassignBorderGatewayRouteRequest struct {
    *common.BaseRequest

    // ZbgId 边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

    // AdvertisedRouteIds 要移除的自定义路由ID集合。
    AdvertisedRouteIds []string `json:"advertisedRouteIds,omitempty"`

}

type UnassignBorderGatewayRouteResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteBorderGatewayRequest 
type DeleteBorderGatewayRequest struct {
    *common.BaseRequest

    // ZbgId 要删除的边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

}

type DeleteBorderGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeInterconnectBorderGatewayRegionsRequest 
type DescribeInterconnectBorderGatewayRegionsRequest struct {
    *common.BaseRequest

    // RegionId 节点ID，用于过滤指定节点。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // DcId 数据中心UUID，用于过滤指定数据中心。
    DcId *string `json:"dcId,omitempty"`

    // DcCode 数据中心代码，用于过滤指定数据中心。
    DcCode *string `json:"dcCode,omitempty"`

}

type DescribeInterconnectBorderGatewayRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeInterconnectBorderGatewayRegionsResponseParams `json:"response,omitempty"`

}

// DescribeInterconnectBorderGatewayRegionsResponseParams 
type DescribeInterconnectBorderGatewayRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionSet 互联节点列表。
    RegionSet []*InterconnectRegion `json:"regionSet,omitempty"`

}

// InterconnectRegion 边界网关互联节点信息。
type InterconnectRegion struct {

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Name 节点名称。
    Name *string `json:"name,omitempty"`

    // DataCenter 关联的数据中心信息。
    DataCenter *InterconnectDataCenter `json:"dataCenter,omitempty"`

}

// InterconnectDataCenter 边界网关互联节点关联的数据中心信息。
type InterconnectDataCenter struct {

    // DcId 数据中心ID。
    DcId *string `json:"dcId,omitempty"`

    // DcCode 数据中心代码。
    DcCode *string `json:"dcCode,omitempty"`

    // Name 数据中心英文名称。
    Name *string `json:"name,omitempty"`

    // CityName 城市英文名称。
    CityName *string `json:"cityName,omitempty"`

    // CountryName 国家英文名称。
    CountryName *string `json:"countryName,omitempty"`

}

// ModifyBorderGatewayInterconnectCidrRequest 
type ModifyBorderGatewayInterconnectCidrRequest struct {
    *common.BaseRequest

    // ZbgId 要修改的边界网关ID。
    // 可通过调用 **DescribeBorderGateways** 获取。
    ZbgId *string `json:"zbgId,omitempty"`

    // InterConnectCidr 互联IP网段。
    // 仅支持169.254.x.x/27。
    InterConnectCidr *string `json:"interConnectCidr,omitempty"`

}

type ModifyBorderGatewayInterconnectCidrResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeUnmanagedEgressIpsRequest 
type DescribeUnmanagedEgressIpsRequest struct {
    *common.BaseRequest

    // UnmanagedEgressIpIds 按照非托管出口IP的唯一ID过滤，每次请求最多支持100个。
    UnmanagedEgressIpIds []string `json:"unmanagedEgressIpIds,omitempty"`

    // RegionId 按照节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 按照所属VPC的唯一ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeUnmanagedEgressIpsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeUnmanagedEgressIpsResponseParams `json:"response,omitempty"`

}

// DescribeUnmanagedEgressIpsResponseParams 
type DescribeUnmanagedEgressIpsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的非托管出口IP总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的非托管出口IP列表。
    DataSet []*UnmanagedEgressIpInfo `json:"dataSet,omitempty"`

}

// UnmanagedEgressIpInfo 描述非托管出口IP的信息。
type UnmanagedEgressIpInfo struct {

    // UnmanagedEgressIpId 非托管出口IP的唯一ID。
    UnmanagedEgressIpId *string `json:"unmanagedEgressIpId,omitempty"`

    // Ip 公网IP地址。
    Ip *string `json:"ip,omitempty"`

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 所属VPC的唯一ID。
    VpcId *string `json:"vpcId,omitempty"`

    // Status 资源状态。
    Status *string `json:"status,omitempty"`

    // NetworkLineType 网络类型。
    NetworkLineType *string `json:"networkLineType,omitempty"`

    // InternetChargeType 网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // BandwidthCap 带宽上限，单位Mbps。
    // 资源未单独配置带宽时返回团队默认带宽上限。
    BandwidthCap *int `json:"bandwidthCap,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// ModifyUnmanagedEgressIpBandwidthLimitModeRequest 
type ModifyUnmanagedEgressIpBandwidthLimitModeRequest struct {
    *common.BaseRequest

    // UnmanagedEgressIpId 非托管出口IP的唯一ID。
    // 可通过调用 **DescribeUnmanagedEgressIps** 获取。
    UnmanagedEgressIpId *string `json:"unmanagedEgressIpId,omitempty"`

    // RateLimitMode 新的限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type ModifyUnmanagedEgressIpBandwidthLimitModeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// InquiryPriceModifyUnmanagedEgressIpBandwidthRequest 
type InquiryPriceModifyUnmanagedEgressIpBandwidthRequest struct {
    *common.BaseRequest

    // UnmanagedEgressIpId 要操作的非托管出口IP。
    // 可通过调用 **DescribeUnmanagedEgressIps** 获取。
    UnmanagedEgressIpId *string `json:"unmanagedEgressIpId,omitempty"`

    // Bandwidth 调整后的带宽上限。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type InquiryPriceModifyUnmanagedEgressIpBandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyUnmanagedEgressIpBandwidthResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyUnmanagedEgressIpBandwidthResponseParams 
type InquiryPriceModifyUnmanagedEgressIpBandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // BandwidthPrice 非托管出口IP的带宽价格。
    // 变更为共享带宽包计费（BandwidthCluster）时为null（免费）。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *UnmanagedEgressIpPreviousPrices `json:"previousPrices,omitempty"`

}

// UnmanagedEgressIpPreviousPrices 变更前各计费项当前生效的价格。
type UnmanagedEgressIpPreviousPrices struct {

    // BandwidthPrice 变更前非托管出口IP的带宽价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

}

// InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest 
type InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeRequest struct {
    *common.BaseRequest

    // UnmanagedEgressIpId 要操作的非托管出口IP。
    // 可通过调用 **DescribeUnmanagedEgressIps** 获取。
    UnmanagedEgressIpId *string `json:"unmanagedEgressIpId,omitempty"`

    // InternetChargeType 要变更的目标网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 带宽限速。
    // 单位：Mbps。
    // 变更为按带宽计费（ByBandwidth）时必传。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // FlowPackage 流量包大小。
    // 单位：TB，为0或0.1的倍数。
    // 变更为流量包计费（ByTrafficPackage）时必传。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

}

type InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponseParams `json:"response,omitempty"`

}

// InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponseParams 
type InquiryPriceChangeUnmanagedEgressIpInternetChargeTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // BandwidthPrice 非托管出口IP的带宽价格。
    // 变更为共享带宽包计费（BandwidthCluster）时为null（免费）。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *UnmanagedEgressIpPreviousPrices `json:"previousPrices,omitempty"`

}

// DescribeQosPolicyGroupsRequest 
type DescribeQosPolicyGroupsRequest struct {
    *common.BaseRequest

    // QosPolicyGroupIds QoS策略组ID列表。
    // 最多支持100个ID查询。
    QosPolicyGroupIds []string `json:"qosPolicyGroupIds,omitempty"`

    // RegionId QoS策略组所在地域ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceId 成员资源ID（EIP、IPv6或UNMANAGED出口IP的console侧UUID）。
    // 返回包含该资源的策略组。
    ResourceId *string `json:"resourceId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为1。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeQosPolicyGroupsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeQosPolicyGroupsResponseParams `json:"response,omitempty"`

}

// DescribeQosPolicyGroupsResponseParams 
type DescribeQosPolicyGroupsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet QoS策略组结果集。
    DataSet []*QosPolicyGroup `json:"dataSet,omitempty"`

}

// QosPolicyGroup QoS策略组信息。
type QosPolicyGroup struct {

    // QosPolicyGroupId QoS策略组ID。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

    // Name QoS策略组名称。
    Name *string `json:"name,omitempty"`

    // RegionId 地域ID。
    RegionId *string `json:"regionId,omitempty"`

    // BandwidthLimit 带宽限制，单位Mbps。
    BandwidthLimit *int64 `json:"bandwidthLimit,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // MemberCount 成员数量。
    MemberCount *int `json:"memberCount,omitempty"`

    // Members 成员列表。
    Members []*QosPolicyGroupMember `json:"members,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroup 所属资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 标签列表。
    Tags *Tags `json:"tags,omitempty"`

}

// QosPolicyGroupMember QoS策略组成员信息。
type QosPolicyGroupMember struct {

    // ResourceId IP资源的ID。
    ResourceId *string `json:"resourceId,omitempty"`

    // IpType IP类型。
    IpType *string `json:"ipType,omitempty"`

}

// CreateQosPolicyGroupRequest 
type CreateQosPolicyGroupRequest struct {
    *common.BaseRequest

    // RegionId QoS策略组所在地域ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Name QoS策略组名称。
    // 长度不能超过64个字符。
    Name *string `json:"name,omitempty"`

    // BandwidthLimit 带宽限制，单位Mbps。
    // 最大不得超过100000000 Mbps。
    BandwidthLimit *int64 `json:"bandwidthLimit,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // ResourceGroupId 资源组ID。
    // 不填则加入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 标签列表。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateQosPolicyGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateQosPolicyGroupResponseParams `json:"response,omitempty"`

}

// CreateQosPolicyGroupResponseParams 
type CreateQosPolicyGroupResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // QosPolicyGroupId 新建QoS策略组ID。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

}

// ModifyQosPolicyGroupRequest 
type ModifyQosPolicyGroupRequest struct {
    *common.BaseRequest

    // QosPolicyGroupId QoS策略组ID。
    // 可通过调用 **DescribeQosPolicyGroups** 获取。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

    // Name QoS策略组新名称。
    // 长度不能超过64个字符。
    Name *string `json:"name,omitempty"`

    // BandwidthLimit 新的带宽限制，单位Mbps。
    // 最大不得超过100000000 Mbps。
    BandwidthLimit *int64 `json:"bandwidthLimit,omitempty"`

    // RateLimitMode 新的限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type ModifyQosPolicyGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AddQosPolicyGroupMembersRequest 
type AddQosPolicyGroupMembersRequest struct {
    *common.BaseRequest

    // QosPolicyGroupId QoS策略组ID。
    // 可通过调用 **DescribeQosPolicyGroups** 获取。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

    // Members 要加入策略组的成员列表。
    Members []*QosPolicyGroupMember `json:"members,omitempty"`

}

type AddQosPolicyGroupMembersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RemoveQosPolicyGroupMembersRequest 
type RemoveQosPolicyGroupMembersRequest struct {
    *common.BaseRequest

    // QosPolicyGroupId QoS策略组ID。
    // 可通过调用 **DescribeQosPolicyGroups** 获取。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

    // ResourceIds 要移出策略组的成员资源ID列表。
    // 不传则移除该策略组的全部成员。
    ResourceIds []string `json:"resourceIds,omitempty"`

}

type RemoveQosPolicyGroupMembersResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteQosPolicyGroupRequest 
type DeleteQosPolicyGroupRequest struct {
    *common.BaseRequest

    // QosPolicyGroupId QoS策略组ID。
    // 可通过调用 **DescribeQosPolicyGroups** 获取。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

}

type DeleteQosPolicyGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeQosPolicyGroupTrafficRequest 
type DescribeQosPolicyGroupTrafficRequest struct {
    *common.BaseRequest

    // QosPolicyGroupId QoS策略组ID。
    // 可通过调用 **DescribeQosPolicyGroups** 获取。
    QosPolicyGroupId *string `json:"qosPolicyGroupId,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Period 数据粒度，单位秒。
    // 支持的值：60、300、600、3600。
    Period *int `json:"period,omitempty"`

}

type DescribeQosPolicyGroupTrafficResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeQosPolicyGroupTrafficResponseParams `json:"response,omitempty"`

}

type DescribeQosPolicyGroupTrafficResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DataSet 流量监控数据点列表。
    DataSet []*TrafficDataPoint `json:"dataSet,omitempty"`

}

// TrafficDataPoint 流量监控数据点。
type TrafficDataPoint struct {

    // Timestamp 数据点时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    Timestamp *string `json:"timestamp,omitempty"`

    // BandwidthIn 入向带宽，单位bps。
    BandwidthIn *int64 `json:"bandwidthIn,omitempty"`

    // BandwidthOut 出向带宽，单位bps。
    BandwidthOut *int64 `json:"bandwidthOut,omitempty"`

}

// DescribeVpcsRequest 
type DescribeVpcsRequest struct {
    *common.BaseRequest

    // VpcIds VPC的ID列表。
    // 最多可传100个ID。
    VpcIds []string `json:"vpcIds,omitempty"`

    // Name 根据VPC名称过滤。
    // 支持模糊查询。
    Name *string `json:"name,omitempty"`

    // CidrBlock 根据VPC的IPv4 CIDR过滤。
    // 支持模糊查询。
    // 主网段与附属网段都会参与匹配，即命中任一网段的VPC都会被返回。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeVpcsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeVpcsResponseParams `json:"response,omitempty"`

}

// DescribeVpcsResponseParams 
type DescribeVpcsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 匹配筛选条件的vpc总数量。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回分页的vpc集合数据。
    DataSet []*VpcInfo `json:"dataSet,omitempty"`

}

// VpcInfo 描述VPC的基本信息。
type VpcInfo struct {

    // VpcId VPC的ID。
    VpcId *string `json:"vpcId,omitempty"`

    // Name VPC的名称。
    Name *string `json:"name,omitempty"`

    // CidrBlock VPC的主IPv4 CIDR。
    // 只包含主网段，附属网段见 `secondaryCidrBlocks`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // SecondaryCidrBlocks VPC的附属IPv4 CIDR列表。
    // 如果没有附属网段，则为空列表。
    SecondaryCidrBlocks []string `json:"secondaryCidrBlocks,omitempty"`

    // Ipv6CidrBlock VPC的内网IPv6 CIDR。
    // 如果为null,说明未开启IPv6。
    Ipv6CidrBlock *string `json:"ipv6CidrBlock,omitempty"`

    // Mtu VPC的MTU（最大传输单元），单位字节。
    Mtu *int `json:"mtu,omitempty"`

    // IsDefault 是否为默认VPC。
    IsDefault *bool `json:"isDefault,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // UsageIpv4Count VPC内已分配的IPv4地址数量。
    UsageIpv4Count *int `json:"usageIpv4Count,omitempty"`

    // UsageIpv6Count VPC内已分配的IPv6地址数量。
    UsageIpv6Count *int `json:"usageIpv6Count,omitempty"`

    // SecurityGroupId 关联的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // DnsZoneIds VPC关联的DNS内网权威域名ID。
    DnsZoneIds []string `json:"dnsZoneIds,omitempty"`

    // ResourceGroup VPC关联的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 该VPC关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// CreateVpcRequest 
type CreateVpcRequest struct {
    *common.BaseRequest

    // Name VPC的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // CidrBlock VPC的主IPv4 CIDR地址段。
    // 创建完成后可调用 **AssociateVpcCidrBlock** 添加附属网段。
    // 掩码范围为9到29，且必须填写网段的起始地址，例如`10.0.0.0/16`。
    // 不能与以下保留网段重叠：`0.0.0.0/8`、`100.64.0.0/10`、`127.0.0.0/8`、`169.254.0.0/16`、`224.0.0.0/4`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Mtu VPC的MTU（最大传输单元）。支持：1300、1500、9000。
    Mtu *int `json:"mtu,omitempty"`

    // EnablePriIpv6 是否开启内网IPv6。
    // 一旦开启，后续无法关闭。
    EnablePriIpv6 *bool `json:"enablePriIpv6,omitempty"`

    // ResourceGroupId VPC所在的资源组ID。
    // 如果不指定资源组，则会放到默认的资源组中。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建VPC时关联的标签。同一资源中标签键不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateVpcResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateVpcResponseParams `json:"response,omitempty"`

}

// CreateVpcResponseParams 
type CreateVpcResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // VpcId 创建的VPC ID。
    VpcId *string `json:"vpcId,omitempty"`

}

// ModifyVpcAttributeRequest 
type ModifyVpcAttributeRequest struct {
    *common.BaseRequest

    // VpcId VPC的ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // VpcName VPC的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-/_和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    VpcName *string `json:"vpcName,omitempty"`

    // CidrBlock 需要修改的主IPv4 CIDR。
    // 本字段只修改主网段，附属网段请通过 **AssociateVpcCidrBlock** 与 **UnassociateVpcCidrBlock** 增删。
    // 掩码范围为9到29，且必须填写网段的起始地址，例如`10.0.0.0/16`。
    // 主网段只能在原网段范围内放大或缩小，即新网段必须与原主网段有重叠；换成与原主网段不相干的网段会被拒绝，主网段也不支持删除。
    // 缩小时，原本落在主网段内的子网必须仍落在新的主网段内，否则请求会被拒绝；附属网段下的子网不受影响。
    // 不能与该VPC已有的附属网段重叠，也不能与以下保留网段重叠：`0.0.0.0/8`、`100.64.0.0/10`、`127.0.0.0/8`、`169.254.0.0/16`、`224.0.0.0/4`。
    // 不传该字段表示不修改主网段。
    // 默认VPC不支持修改CIDR。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // EnableIPv6 是否开启IPv6内网CIDR。
    // 当前仅允许打开(`true`)，一旦开启将无法关闭。
    EnableIPv6 *bool `json:"enableIPv6,omitempty"`

    // SecurityGroupId 修改VPC绑定的安全组ID。
    // 如果不指定，则不会修改。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type ModifyVpcAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyVpcsAttributeRequest 
type ModifyVpcsAttributeRequest struct {
    *common.BaseRequest

    // VpcIds 需要修改的VPC ID列表。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcIds []string `json:"vpcIds,omitempty"`

    // Name VPC的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifyVpcsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteVpcRequest 
type DeleteVpcRequest struct {
    *common.BaseRequest

    // VpcId 要删除的VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

}

type DeleteVpcResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeSubnetRegionsRequest 
type DescribeSubnetRegionsRequest struct {
    *common.BaseRequest

    // RegionIds 根据节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionIds []string `json:"regionIds,omitempty"`

}

type DescribeSubnetRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeSubnetRegionsResponseParams `json:"response,omitempty"`

}

// DescribeSubnetRegionsResponseParams 
type DescribeSubnetRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionSet 支持子网的节点信息。
    RegionSet []*RegionInfo `json:"regionSet,omitempty"`

}

// RegionInfo 节点信息。
type RegionInfo struct {

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // RegionName 节点名称。
    RegionName *string `json:"regionName,omitempty"`

    // RegionTitle 节点标题。
    RegionTitle *string `json:"regionTitle,omitempty"`

    // EnablePubIpv6 是否支持IPv6。
    EnablePubIpv6 *bool `json:"enablePubIpv6,omitempty"`

}

// DescribeSubnetsRequest 
type DescribeSubnetsRequest struct {
    *common.BaseRequest

    // SubnetIds 根据子网的ID进行筛选。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // Name 根据子网的名称进行筛选。
    // 该字段支持模糊搜索。
    Name *string `json:"name,omitempty"`

    // CidrBlock 根据子网的CIDR进行筛选。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // RegionId 根据子网所在的节点进行筛选。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // VpcIds 根据所属VPC的ID进行筛选。
    // 最多支持100个VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcIds []string `json:"vpcIds,omitempty"`

    // DhcpOptionsSetId 子网绑定的DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

}

type DescribeSubnetsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeSubnetsResponseParams `json:"response,omitempty"`

}

// DescribeSubnetsResponseParams 
type DescribeSubnetsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 子网的结果集。
    DataSet []*SubnetInfo `json:"dataSet,omitempty"`

}

// SubnetInfo 描述子网的基本信息。
type SubnetInfo struct {

    // SubnetId 子网的ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // RegionId 子网所在节点的ID。
    RegionId *string `json:"regionId,omitempty"`

    // Name 子网的名称。
    Name *string `json:"name,omitempty"`

    // CidrBlock 子网的IPv4 CIDR地址段。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // GatewayIpAddress 网关地址。
    GatewayIpAddress *string `json:"gatewayIpAddress,omitempty"`

    // Ipv6CidrBlock 子网主IPv6网段。
    // 全部网段见`ipv6CidrBlocks`。
    // 当IP堆栈类型不包含IPv6时为null。
    Ipv6CidrBlock *string `json:"ipv6CidrBlock,omitempty"`

    // Ipv6GatewayIpAddress IPv6的网关地址。
    Ipv6GatewayIpAddress *string `json:"ipv6GatewayIpAddress,omitempty"`

    // StackType 子网的IP堆栈类型。
    StackType *string `json:"stackType,omitempty"`

    // Ipv6Type 子网的IPv6类型。可选值：Private（内网）、Public（公网）。当IP堆栈类型不包含IPv6时为null。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // VpcId 子网所属VPC的ID。
    VpcId *string `json:"vpcId,omitempty"`

    // VpcName 子网所属VPC的名称。
    VpcName *string `json:"vpcName,omitempty"`

    // UsageIpv4Count 子网已使用IPv4数量。
    UsageIpv4Count *int `json:"usageIpv4Count,omitempty"`

    // UsageIpv6Count 子网已使用IPv6数量。
    UsageIpv6Count *int `json:"usageIpv6Count,omitempty"`

    // CreateTime 子网的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // IsDefault 是否为默认子网。
    IsDefault *bool `json:"isDefault,omitempty"`

    // DhcpOptionsSetId DHCP选项集ID。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // Ipv6MaskLength 分配给虚拟机的IPv6前缀长度。当IP堆栈类型不包含IPv6时为null。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

    // Ipv6CidrBlocks 子网的全部IPv6网段。
    // `ipv6CidrBlock`、`ipv6GatewayIpAddress`、`ipv6MaskLength`取其中主网段的值。
    // 当IP堆栈类型不包含IPv6时为空列表。
    Ipv6CidrBlocks []*SubnetIpv6CidrBlockInfo `json:"ipv6CidrBlocks,omitempty"`

}

// SubnetIpv6CidrBlockInfo 子网的IPv6网段信息。
type SubnetIpv6CidrBlockInfo struct {

    // CidrBlock IPv6网段，例如`2001:db8::/64`。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Ipv6Type IPv6的类型。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // IsPrimary 是否为子网的主IPv6网段。
    // 新建网卡或实例时，IPv6地址从主网段分配。
    IsPrimary *bool `json:"isPrimary,omitempty"`

    // Ipv6MaskLength 分配给虚拟机（VM）的IPv6前缀长度。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

    // GatewayIpAddress IPv6网关地址。
    GatewayIpAddress *string `json:"gatewayIpAddress,omitempty"`

    // Isp 公网IPv6网段的线路类型。
    // 内网IPv6网段为null。
    Isp *string `json:"isp,omitempty"`

    // PoolId 网段所属的IP池ID。
    // 仅公网IPv6网段有值。
    PoolId *string `json:"poolId,omitempty"`

    // IsDefaultPool 是否来自系统默认IP池。
    // 内网IPv6网段恒为`false`。
    IsDefaultPool *bool `json:"isDefaultPool,omitempty"`

    // Ipv6CidrBlockId 网段来源的公网IPv6 CIDR ID。
    // 仅当网段从指定的公网IPv6 CIDR切分时有值。
    Ipv6CidrBlockId *string `json:"ipv6CidrBlockId,omitempty"`

    // UsedIpv6Count 网段内已分配的IPv6数量（包括网卡和负载均衡占用的地址）。
    UsedIpv6Count *int `json:"usedIpv6Count,omitempty"`

}

// CreateSubnetRequest 
type CreateSubnetRequest struct {
    *common.BaseRequest

    // VpcId 需要添加子网的VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // Name 子网名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、连字符(-)、下划线(_)、斜杠(/)、英文句点(.)和空格。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // RegionId 子网所在节点的ID。
    // 必须是VPC所在节点之一。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // StackType 子网的IP堆栈类型。可选值：IPv4（仅IPv4）、IPv4_IPv6（IPv4和IPv6双栈）、IPv6（仅IPv6）。
    StackType *string `json:"stackType,omitempty"`

    // CidrBlock 子网的IPv4 CIDR地址段。
    // 当`stackType`包含`IPv4`时，该字段必填。
    // 指定的CIDR地址段必须属于VPC的CIDR范围内。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Ipv6Type IPv6的类型。
    // 当`stackType`包含`IPv6`时，该字段必填。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // DhcpOptionsSetId 要绑定的DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // Ipv6CidrBlockId 公网IPv6 CIDR ID。
    // 该字段仅当`ipv6Type`是公网(`Public`)时允许指定。
    // 如果不指定，将从系统默认IP池里分配。
    Ipv6CidrBlockId *string `json:"ipv6CidrBlockId,omitempty"`

    // Ipv6MaskLength 分配给虚拟机（VM）的IPv6 CIDR前缀的大小。
    // 当未显式传递时，默认值为96。
    // 最小必须大于或等于子网IPv6网段的前缀（指定`ipv6CidrBlockId`时为该CIDR的子网前缀；内网IPv6或从系统默认IP池分配时为64），最大不能超过96。
    // 设置后不支持修改。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

}

type CreateSubnetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateSubnetResponseParams `json:"response,omitempty"`

}

// CreateSubnetResponseParams 
type CreateSubnetResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SubnetId 创建的子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

}

// ModifySubnetAttributeRequest 
type ModifySubnetAttributeRequest struct {
    *common.BaseRequest

    // SubnetId 子网的ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // SubnetName 子网的名称。
    // 仅支持输入字母、数字、连字符(-)、下划线(_)、斜杠(/)、英文句点(.)和空格。
    // 且必须以数字或字母开头和结尾。
    SubnetName *string `json:"subnetName,omitempty"`

    // CidrBlock 需要修改的IPv4 CIDR Block。
    // 仅支持有IPv4堆栈类型的子网。
    CidrBlock *string `json:"cidrBlock,omitempty"`

}

type ModifySubnetAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifySubnetsAttributeRequest 
type ModifySubnetsAttributeRequest struct {
    *common.BaseRequest

    // SubnetIds 需要修改的子网ID列表。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // Name 修改的子网名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、连字符(-)、下划线(_)、斜杠(/)、英文句点(.)和空格。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

}

type ModifySubnetsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifySubnetStackTypeRequest 
type ModifySubnetStackTypeRequest struct {
    *common.BaseRequest

    // SubnetId 要操作的子网的ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // StackType 子网堆栈类型。
    // `IPv4_IPv6`: 开启公网IPv6; 公网或内网由`ipv6Type`指定。
    // `IPv4`: 将关闭IPv6，关闭前须确保子网内已无IPv6地址被占用：网卡的IPv6通过 **UnassignNetworkInterfaceIpv6** 删除，负载均衡的IPv6 VIP通过 **DeleteIpv6Addresses** 删除。
    StackType *string `json:"stackType,omitempty"`

    // Ipv6Type IPv6的类型。
    // 当`stackType`为`IPv4_IPv6`时必填。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // Ipv6CidrBlockId 公网IPv6 CIDR ID。
    // 该字段仅当`ipv6Type`是公网(`Public`)时允许指定。
    // 如果不指定，将从系统默认IP池里分配。
    Ipv6CidrBlockId *string `json:"ipv6CidrBlockId,omitempty"`

    // Ipv6MaskLength 分配给虚拟机（VM）的IPv6 CIDR前缀的大小。
    // 当未显式传递时，默认值为96。
    // 最小必须大于或等于子网IPv6网段的前缀（指定`ipv6CidrBlockId`时为该CIDR的子网前缀；内网IPv6或从系统默认IP池分配时为64），最大不能超过96。
    // 设置后不支持修改。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

}

type ModifySubnetStackTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *ModifySubnetStackTypeResponseParams `json:"response,omitempty"`

}

// ModifySubnetStackTypeResponseParams 
type ModifySubnetStackTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Ipv6CidrBlock 分配的IPv6地址段。
    Ipv6CidrBlock *string `json:"ipv6CidrBlock,omitempty"`

}

// DeleteSubnetRequest 
type DeleteSubnetRequest struct {
    *common.BaseRequest

    // SubnetId 要删除的子网ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

}

type DeleteSubnetResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateSubnetsRequest 
type CreateSubnetsRequest struct {
    *common.BaseRequest

    // VpcId 需要添加子网的VPC ID。
    // 批量创建的子网均属于同一个VPC。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // Subnets 待创建的子网列表。
    // 单次请求最多支持创建10个子网。
    // 该批次内的子网要么全部创建成功，要么全部不创建。
    Subnets []*SubnetCreateItem `json:"subnets,omitempty"`

}

// SubnetCreateItem 批量创建子网的单项参数。
type SubnetCreateItem struct {

    // Name 子网名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、连字符(-)、下划线(_)、斜杠(/)、英文句点(.)和空格。
    // 且必须以数字或字母开头和结尾。
    Name *string `json:"name,omitempty"`

    // RegionId 子网所在节点的ID。
    // 必须是VPC所在节点之一。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // StackType 子网的IP堆栈类型。
    // 可选值：IPv4（仅IPv4）、IPv4_IPv6（IPv4和IPv6双栈）、IPv6（仅IPv6）。
    StackType *string `json:"stackType,omitempty"`

    // CidrBlock 子网的IPv4 CIDR地址段。
    // 当`stackType`包含`IPv4`时，该字段必填。
    // 指定的CIDR地址段必须属于VPC的CIDR范围内，且不能与VPC下已有子网或本次批量请求中的其他子网CIDR重叠。
    CidrBlock *string `json:"cidrBlock,omitempty"`

    // Ipv6Type IPv6的类型。
    // 当`stackType`包含`IPv6`时，该字段必填。
    Ipv6Type *string `json:"ipv6Type,omitempty"`

    // DhcpOptionsSetId 要绑定的DHCP选项集ID。
    // 可通过调用 **DescribeDhcpOptionsSets** 获取。
    DhcpOptionsSetId *string `json:"dhcpOptionsSetId,omitempty"`

    // Ipv6CidrBlockId 公网IPv6 CIDR ID。
    // 该字段仅当`ipv6Type`是公网(`Public`)时允许指定。
    // 如果不指定，将从系统默认IP池里分配。
    Ipv6CidrBlockId *string `json:"ipv6CidrBlockId,omitempty"`

    // Ipv6MaskLength 分配给虚拟机（VM）的IPv6 CIDR前缀的大小。
    // 当未显式传递时，默认值为96。
    // 最小必须大于或等于子网IPv6网段的前缀（指定`ipv6CidrBlockId`时为该CIDR的子网前缀；内网IPv6或从系统默认IP池分配时为64），最大不能超过96。
    // 设置后不支持修改。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

}

type CreateSubnetsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateSubnetsResponseParams `json:"response,omitempty"`

}

// CreateSubnetsResponseParams 
type CreateSubnetsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SubnetIds 创建的子网ID列表，顺序与请求中的子网列表一致。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

// DeleteSubnetsRequest 
type DeleteSubnetsRequest struct {
    *common.BaseRequest

    // SubnetIds 要删除的子网ID列表。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

type DeleteSubnetsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteSubnetsResponseParams `json:"response,omitempty"`

}

// DeleteSubnetsResponseParams 
type DeleteSubnetsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedSubnets 删除失败的子网详情列表。
    // 若全量成功则为空。
    FailedSubnets []*DeleteSubnetsFailedItem `json:"failedSubnets,omitempty"`

}

// DeleteSubnetsFailedItem 批量删除子网中单个失败项的详情。
type DeleteSubnetsFailedItem struct {

    // SubnetId 删除失败的子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // ErrorCode 错误码。
    ErrorCode *string `json:"errorCode,omitempty"`

    // ErrorMsg 错误消息。
    ErrorMsg *string `json:"errorMsg,omitempty"`

}

// AssociateVpcCidrBlockRequest 
type AssociateVpcCidrBlockRequest struct {
    *common.BaseRequest

    // VpcId VPC的ID。
    // 默认VPC不支持添加附属网段。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // CidrBlock 要添加的附属IPv4 CIDR。
    // 掩码范围为9到29，且必须填写网段的起始地址，例如`10.0.0.0/16`。
    // 不能与该VPC的主网段及已有的附属网段重叠。
    // 不能与以下保留网段重叠：`0.0.0.0/8`、`100.64.0.0/10`、`127.0.0.0/8`、`169.254.0.0/16`、`224.0.0.0/4`。
    // 单个VPC的网段数量上限由配额`ZEC_CIDR_IPv4_Blocks_per_VPC`控制，默认为5个，可申请提升。
    // 该配额统计的是主网段与附属网段的**总数**，因此默认配额下最多可添加4个附属网段。
    CidrBlock *string `json:"cidrBlock,omitempty"`

}

type AssociateVpcCidrBlockResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnassociateVpcCidrBlockRequest 
type UnassociateVpcCidrBlockRequest struct {
    *common.BaseRequest

    // VpcId VPC的ID。
    // 默认VPC不支持移除附属网段。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // CidrBlock 要移除的附属IPv4 CIDR。
    // 必须与该VPC上已有的某个附属网段完全一致。
    // 只能移除附属网段：传入主网段会被拒绝，主网段不支持删除，只能通过 **ModifyVpcAttribute** 在原网段内放大或缩小。
    // 该附属网段下不能存在子网，否则请求会被拒绝；请先删除该网段下的所有子网。
    // 附属网段不支持修改，如需调整大小，请先移除再重新调用 **AssociateVpcCidrBlock** 添加。
    CidrBlock *string `json:"cidrBlock,omitempty"`

}

type UnassociateVpcCidrBlockResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssociateSubnetIpv6CidrBlocksRequest 
type AssociateSubnetIpv6CidrBlocksRequest struct {
    *common.BaseRequest

    // SubnetId 子网的ID。
    // 仅支持IPv6类型为公网(`Public`)的子网。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // Ipv6CidrBlocks 要添加的IPv6网段列表。
    // 单个子网的IPv6网段数量上限由配额`ZEC_CIDR_IPv6_Blocks_per_subnet`控制，默认为10个，可申请提升；该配额统计的是子网已有网段与本次添加网段的**总数**。
    Ipv6CidrBlocks []*Ipv6CidrBlockItem `json:"ipv6CidrBlocks,omitempty"`

}

// Ipv6CidrBlockItem 要添加的IPv6网段。
type Ipv6CidrBlockItem struct {

    // Ipv6CidrBlockId 公网IPv6 CIDR ID，将从该CIDR中切分网段。
    // 必须与子网在同一节点。
    // 如果不指定，将从系统默认IP池里分配，且每个子网最多只能有1个来自系统默认IP池的网段。
    // 可通过调用 **DescribeIpv6Cidrs** 获取。
    Ipv6CidrBlockId *string `json:"ipv6CidrBlockId,omitempty"`

    // Amount 要添加的网段数量。
    // 默认为1。
    // 指定`ipv6CidrBlockId`时，不能超过该CIDR剩余可切分的网段数；未指定`ipv6CidrBlockId`时只能为1。
    Amount *int `json:"amount,omitempty"`

    // Ipv6MaskLength 分配给虚拟机（VM）的IPv6前缀长度。
    // 未传时默认为96。
    // 最小必须大于或等于网段的前缀长度（指定`ipv6CidrBlockId`时为该CIDR的子网前缀；从系统默认IP池分配时为64），最大不能超过96。
    Ipv6MaskLength *int `json:"ipv6MaskLength,omitempty"`

}

type AssociateSubnetIpv6CidrBlocksResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *AssociateSubnetIpv6CidrBlocksResponseParams `json:"response,omitempty"`

}

// AssociateSubnetIpv6CidrBlocksResponseParams 
type AssociateSubnetIpv6CidrBlocksResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Ipv6CidrBlocks 本次添加的IPv6网段列表。
    Ipv6CidrBlocks []*SubnetIpv6CidrBlockInfo `json:"ipv6CidrBlocks,omitempty"`

}

// UnassociateSubnetIpv6CidrBlockRequest 
type UnassociateSubnetIpv6CidrBlockRequest struct {
    *common.BaseRequest

    // SubnetId 子网的ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // Ipv6CidrBlock 要释放的IPv6网段，例如`2001:db8::/64`。
    // 网段内不能有已分配的IPv6地址；子网至少需保留1个IPv6网段。
    // 可通过调用 **DescribeSubnets** 获取。
    Ipv6CidrBlock *string `json:"ipv6CidrBlock,omitempty"`

}

type UnassociateSubnetIpv6CidrBlockResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DescribeNatGatewayRegionsRequest struct {
    *common.BaseRequest

}

type DescribeNatGatewayRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNatGatewayRegionsResponseParams `json:"response,omitempty"`

}

// DescribeNatGatewayRegionsResponseParams 
type DescribeNatGatewayRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // RegionIds 节点ID集合。
    RegionIds []string `json:"regionIds,omitempty"`

}

// DescribeAvailableBorderGatewayRequest 
type DescribeAvailableBorderGatewayRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

}

type DescribeAvailableBorderGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeAvailableBorderGatewayResponseParams `json:"response,omitempty"`

}

// DescribeAvailableBorderGatewayResponseParams 
type DescribeAvailableBorderGatewayResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ZbgId 可绑定NAT的边界网关ID。
    ZbgId *string `json:"zbgId,omitempty"`

}

// InquiryPriceCreateNatGatewayRequest 
type InquiryPriceCreateNatGatewayRequest struct {
    *common.BaseRequest

    // RegionId 区域节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

}

type InquiryPriceCreateNatGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceCreateNatGatewayResponseParams `json:"response,omitempty"`

}

// InquiryPriceCreateNatGatewayResponseParams 
type InquiryPriceCreateNatGatewayResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NatGatewayPrice NAT网关的价格。
    NatGatewayPrice *PriceItem `json:"natGatewayPrice,omitempty"`

    // CuPrice NAT网关CU的价格。
    CuPrice *PriceItem `json:"cuPrice,omitempty"`

}

// CreateNatGatewayRequest 
type CreateNatGatewayRequest struct {
    *common.BaseRequest

    // RegionId 区域节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId NAT网关所属的VPC网络ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // Name NAT网关的名称。
    // 长度为2～63个字符。
    Name *string `json:"name,omitempty"`

    // SubnetIds NAT网关关联的子网ID集合。
    // 如果未指定，则指定区域的所有子网将自动关联NAT网关。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // SecurityGroupId 安全组ID。
    // 如果未指定，则指定VPC所属的安全组ID。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // ResourceGroupId 资源组ID。
    // 如果不指定，则会创建在默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建NAT网关时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

    // DryRun 是否只预检本次请求。
    // 为`true`时只做受理校验（VPC、子网、安全组、配额等），不创建NAT网关、不产生订单；校验不通过时返回对应错误码，通过时`orderNumber`与`natGatewayId`为空。
    DryRun *bool `json:"dryRun,omitempty"`

}

type CreateNatGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateNatGatewayResponseParams `json:"response,omitempty"`

}

// CreateNatGatewayResponseParams 
type CreateNatGatewayResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // OrderNumber 下单编号。
    OrderNumber *string `json:"orderNumber,omitempty"`

    // NatGatewayId NAT网关唯一ID。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

}

// DescribeNatGatewaysRequest 
type DescribeNatGatewaysRequest struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 根据NAT网关所属的VPC网络ID过滤。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // NatGatewayIds NAT网关ID集合。
    // 实例ID数量上限为100个。
    NatGatewayIds []string `json:"natGatewayIds,omitempty"`

    // Name NAT网关名称。
    Name *string `json:"name,omitempty"`

    // Status NAT网关状态。
    Status *string `json:"status,omitempty"`

    // SecurityGroupId 根据NAT网关所属的安全组ID过滤。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeNatGatewaysResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNatGatewaysResponseParams `json:"response,omitempty"`

}

// DescribeNatGatewaysResponseParams 
type DescribeNatGatewaysResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的NAT网关总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的NAT网关列表。
    DataSet []*NatGateway `json:"dataSet,omitempty"`

}

// NatGateway 描述NAT网关的信息。
type NatGateway struct {

    // NatGatewayId NAT网关唯一ID。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // VpcId NAT网关所属的VPC网络ID。
    VpcId *string `json:"vpcId,omitempty"`

    // RegionId 区域节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Status NAT网关的状态。
    Status *string `json:"status,omitempty"`

    // Name NAT网关的名称。
    Name *string `json:"name,omitempty"`

    // SubnetIds NAT网关关联的子网ID集合。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // IsAllSubnets 是否节点内所有子网关联了NAT网关。
    IsAllSubnets *bool `json:"isAllSubnets,omitempty"`

    // EipIds NAT网关所关联的EIP ID集合。
    EipIds []string `json:"eipIds,omitempty"`

    // ZbgId 边界网关ID。
    ZbgId *string `json:"zbgId,omitempty"`

    // IcmpReplyEnabled 是否开启ICMP代回。
    IcmpReplyEnabled *bool `json:"icmpReplyEnabled,omitempty"`

    // SecurityGroupId 边界网关关联的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // CreateTime 创建时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    CreateTime *string `json:"createTime,omitempty"`

    // ExpiredTime 到期时间。
    // 按照ISO8601标准表示，使用UTC时间，格式为：YYYY-MM-ddTHH:mm:ssZ。
    ExpiredTime *string `json:"expiredTime,omitempty"`

    // Tags 该CIDR地址段关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// DescribeNatGatewayDetailRequest 
type DescribeNatGatewayDetailRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

}

type DescribeNatGatewayDetailResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNatGatewayDetailResponseParams `json:"response,omitempty"`

}

// DescribeNatGatewayDetailResponseParams 
type DescribeNatGatewayDetailResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // NatGatewayId NAT网关唯一ID。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // Name NAT网关名称。
    Name *string `json:"name,omitempty"`

    // Snats SNAT网关规则集合。
    Snats []*SnatEntry `json:"snats,omitempty"`

    // Dnats DNAT网关规则集合。
    Dnats []*DnatEntry `json:"dnats,omitempty"`

}

// SnatEntry 描述SNAT规则的信息。
type SnatEntry struct {

    // SnatEntryId SNAT规则ID。
    SnatEntryId *string `json:"snatEntryId,omitempty"`

    // Cidrs CIDR网段。
    // 不传时默认为`0.0.0.0/0`。
    // `cidrs`和`snatSubnets`不会同时存在。
    Cidrs []string `json:"cidrs,omitempty"`

    // EipIds SNAT规则添加的弹性公网IP ID集合。
    EipIds []string `json:"eipIds,omitempty"`

    // IsAllEip 弹性公网IP是否为所有的NAT网关上的公网弹性IP。
    IsAllEip *bool `json:"isAllEip,omitempty"`

    // SnatSubnets SNAT规则添加的subnet ID集合。
    SnatSubnets []*SnatSubnet `json:"snatSubnets,omitempty"`

}

// SnatSubnet Snat规则添加的子网集合。
type SnatSubnet struct {

    // SubnetId 子网的ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // Cidr 子网的CIDR。
    Cidr *string `json:"cidr,omitempty"`

}

// DnatEntry 描述DNAT规则的信息。
type DnatEntry struct {

    // DnatEntryId DNAT规则ID。
    DnatEntryId *string `json:"dnatEntryId,omitempty"`

    // Status DNAT规则状态。
    Status *string `json:"status,omitempty"`

    // PrivateIp DNAT规则的内网IP地址。
    PrivateIp *string `json:"privateIp,omitempty"`

    // EipId DNAT规则添加的eip ID。
    EipId *string `json:"eipId,omitempty"`

    // Protocol DNAT规则的协议类型。
    Protocol *string `json:"protocol,omitempty"`

    // ListenerPort DNAT规则端口转发的外部端口或端口段，取值范围1-65535。
    ListenerPort *string `json:"listenerPort,omitempty"`

    // InternalPort DNAT规则端口转发的内部端口或端口段，取值范围1-65535。
    InternalPort *string `json:"internalPort,omitempty"`

}

// ModifyNatGatewayAttributeRequest 
type ModifyNatGatewayAttributeRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // Name NAT网关的名称。
    // 长度为2～63个字符。
    Name *string `json:"name,omitempty"`

    // SubnetIds NAT网关的子网ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // IsAllSubnet NAT网关对应的子网是否应用所有子网。
    // 该字段不能和`subnetIds`同时设置。
    IsAllSubnet *bool `json:"isAllSubnet,omitempty"`

    // IcmpReplyEnabled 是否开启ICMP代回。
    IcmpReplyEnabled *bool `json:"icmpReplyEnabled,omitempty"`

    // SecurityGroupId 修改NAT网关绑定的目标安全组ID。
    // 目前一张NAT网关只能关联一个安全组。
    // 指定该字段会解绑NAT网关原来的安全组。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type ModifyNatGatewayAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// RenewNatGatewayRequest 
type RenewNatGatewayRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

}

type RenewNatGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteNatGatewayRequest 
type DeleteNatGatewayRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

}

type DeleteNatGatewayResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateSnatEntryRequest 
type CreateSnatEntryRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // EipIds SNAT规则添加的弹性公网IP集合。
    // 指定的公网IP ID必须属于NAT网关上绑定的公网弹性IP。
    // 为空则代表与该NAT网关绑定的所有的弹性公网IP。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // Cidr 源CIDR网段。
    // 该字段已废弃，请使用`sourceCidrBlocks`。
    Cidr *string `json:"cidr,omitempty"`

    // SourceCidrBlocks 源CIDR地址段列表。
    // 与`subnetIds`必须指定其中的一种。
    // 如果使用全地址段，指定为`0.0.0.0/0`。
    SourceCidrBlocks []string `json:"sourceCidrBlocks,omitempty"`

    // SubnetIds 指定子网ID集合。
    // 该参数表示该子网内的实例均可以通过`SNAT`规则访问外部网络。
    // 与`sourceCidrBlocks`必须指定其中的一种。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

type CreateSnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateSnatEntryResponseParams `json:"response,omitempty"`

}

// CreateSnatEntryResponseParams 
type CreateSnatEntryResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SnatEntryId SNAT规则唯一ID。
    SnatEntryId *string `json:"snatEntryId,omitempty"`

}

// ModifySnatEntryRequest 
type ModifySnatEntryRequest struct {
    *common.BaseRequest

    // SnatEntryId SNAT规则ID。
    SnatEntryId *string `json:"snatEntryId,omitempty"`

    // EipIds SNAT规则添加的弹性公网IP ID集合。
    // 如果需要改为NAT网关上的所有弹性公网IP，请指定`isAllEip`=`true`。
    // 可通过调用 **DescribeEips** 获取。
    EipIds []string `json:"eipIds,omitempty"`

    // IsAllEip 弹性公网IP是否为所有的NAT网关上的公网弹性IP。
    IsAllEip *bool `json:"isAllEip,omitempty"`

    // Cidr 源CIDR网段。
    // 该字段已废弃，请使用`sourceCidrBlocks`。
    Cidr *string `json:"cidr,omitempty"`

    // SourceCidrBlocks 源CIDR地址段列表。
    // 与`subnetIds`必须指定其中的一种。
    // 如果使用全地址段，指定为`0.0.0.0/0`。
    SourceCidrBlocks []string `json:"sourceCidrBlocks,omitempty"`

    // SubnetIds 要修改的子网ID集合。
    // 该参数表示该子网内的实例均可以通过`SNAT`规则访问外部网络。
    // 与`sourceCidrBlocks`必须指定其中的一种。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetIds []string `json:"subnetIds,omitempty"`

}

type ModifySnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteSnatEntryRequest 
type DeleteSnatEntryRequest struct {
    *common.BaseRequest

    // SnatEntryId SNAT规则ID。
    SnatEntryId *string `json:"snatEntryId,omitempty"`

}

type DeleteSnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateDnatEntryRequest 
type CreateDnatEntryRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // EipId DNAT规则添加的弹性公网ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // PrivateIp DNAT规则的内网IP地址。
    PrivateIp *string `json:"privateIp,omitempty"`

    // Protocol DNAT规则的协议类型。
    // 如果要转发所有流量，端口不变，请指定协议类型为`Any`且内部端口和公网外部端口不要设置。
    Protocol *string `json:"protocol,omitempty"`

    // ListenerPort DNAT规则端口转发的外部公网端口或端口段。
    // 可使用连字符（-）指定端口范围，例如：80-100，公网和内网端口数量需保持一致。
    // 取值范围1-65535。
    // 仅在协议类型不为`Any`时生效。
    ListenerPort *string `json:"listenerPort,omitempty"`

    // InternalPort DNAT规则端口转发的内部端口或端口段。
    // 可使用连字符（-）指定端口范围，例如：80-100，公网和内网端口数量需保持一致。
    // 取值范围1-65535。
    // 仅在协议类型不为`Any`时生效。
    InternalPort *string `json:"internalPort,omitempty"`

}

type CreateDnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateDnatEntryResponseParams `json:"response,omitempty"`

}

// CreateDnatEntryResponseParams 
type CreateDnatEntryResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // DnatEntryId DNAT规则唯一ID。
    DnatEntryId *string `json:"dnatEntryId,omitempty"`

}

// ModifyDnatEntryRequest 
type ModifyDnatEntryRequest struct {
    *common.BaseRequest

    // DnatEntryId DNAT规则ID。
    DnatEntryId *string `json:"dnatEntryId,omitempty"`

    // EipId 修改DNAT关联的弹性公网IP ID。
    // 可通过调用 **DescribeEips** 获取。
    EipId *string `json:"eipId,omitempty"`

    // PrivateIp DNAT规则的内网IP地址。
    PrivateIp *string `json:"privateIp,omitempty"`

    // Protocol DNAT规则的协议类型。
    Protocol *string `json:"protocol,omitempty"`

    // ListenerPort DNAT规则端口转发的外部端口或端口段，取值范围1-65535。
    ListenerPort *string `json:"listenerPort,omitempty"`

    // InternalPort DNAT规则端口转发的内部端口或端口段，取值范围1-65535。
    InternalPort *string `json:"internalPort,omitempty"`

}

type ModifyDnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteDnatEntryRequest 
type DeleteDnatEntryRequest struct {
    *common.BaseRequest

    // DnatEntryId DNAT规则ID。
    DnatEntryId *string `json:"dnatEntryId,omitempty"`

}

type DeleteDnatEntryResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeNatGatewayNewConnsMonitorDataRequest 
type DescribeNatGatewayNewConnsMonitorDataRequest struct {
    *common.BaseRequest

    // NatGatewayId NAT网关ID。
    // 可通过调用 **DescribeNatGateways** 获取。
    NatGatewayId *string `json:"natGatewayId,omitempty"`

    // MetricType 新建连接数监控指标类型。
    MetricType *string `json:"metricType,omitempty"`

    // StartTime 查询开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 查询结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // Step 查询数据点间隔。
    // 单位为分钟。
    // 支持参数：1,5,15,60,360,1440,10080。
    Step *int `json:"step,omitempty"`

}

type DescribeNatGatewayNewConnsMonitorDataResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNatGatewayNewConnsMonitorDataResponseParams `json:"response,omitempty"`

}

// DescribeNatGatewayNewConnsMonitorDataResponseParams 
type DescribeNatGatewayNewConnsMonitorDataResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // AllMaxValue All（入+出之和）数据点的最大值。
    AllMaxValue *float64 `json:"allMaxValue,omitempty"`

    // AllMinValue All（入+出之和）数据点的最小值。
    AllMinValue *float64 `json:"allMinValue,omitempty"`

    // AllAvgValue All（入+出之和）数据点的平均值。
    AllAvgValue *float64 `json:"allAvgValue,omitempty"`

    // InMaxValue In（入方向）数据点的最大值。
    InMaxValue *float64 `json:"inMaxValue,omitempty"`

    // InMinValue In（入方向）数据点的最小值。
    InMinValue *float64 `json:"inMinValue,omitempty"`

    // InAvgValue In（入方向）数据点的平均值。
    InAvgValue *float64 `json:"inAvgValue,omitempty"`

    // OutMaxValue Out（出方向）数据点的最大值。
    OutMaxValue *float64 `json:"outMaxValue,omitempty"`

    // OutMinValue Out（出方向）数据点的最小值。
    OutMinValue *float64 `json:"outMinValue,omitempty"`

    // OutAvgValue Out（出方向）数据点的平均值。
    OutAvgValue *float64 `json:"outAvgValue,omitempty"`

    // DataList 监控数据集合。
    DataList []*NatNewConnsValue `json:"dataList,omitempty"`

}

// NatNewConnsValue 描述NAT网关新建连接数（CPS）监控指标的数据值。
type NatNewConnsValue struct {

    // Time 数据点时间。
    Time *string `json:"time,omitempty"`

    // AllValue All（入+出之和）的值。
    // 如果该值为null,表示取不到相应的值。
    AllValue *float64 `json:"allValue,omitempty"`

    // InValue In（入方向）的值。
    // 如果该值为null,表示取不到相应的值。
    InValue *float64 `json:"inValue,omitempty"`

    // OutValue Out（出方向）的值。
    // 如果该值为null,表示取不到相应的值。
    OutValue *float64 `json:"outValue,omitempty"`

}

// CreatePolicyRequest 
type CreatePolicyRequest struct {
    *common.BaseRequest

    // PolicyName 防护策略的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    PolicyName *string `json:"policyName,omitempty"`

    // ResourceGroupId 创建后防护策略所在的资源组ID，如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // BlackIpList 黑名单列表。
    BlackIpList []string `json:"blackIpList,omitempty"`

    // WhiteIpList 白名单列表。
    WhiteIpList []string `json:"whiteIpList,omitempty"`

    // IpBlackTimeout 黑名单超时时间, 单位:分钟。
    IpBlackTimeout *int `json:"ipBlackTimeout,omitempty"`

    // Ports 端口封禁, 支持TCP和UDP。
    Ports []*DdosPolicyPort `json:"ports,omitempty"`

    // BlockProtocol 开启的封禁协议。
    // 不能同时开启UDP和TCP。
    BlockProtocol []string `json:"blockProtocol,omitempty"`

    // BlockRegions 封禁的区域。
    BlockRegions []string `json:"blockRegions,omitempty"`

    // Finger 指纹过滤相关配置。
    Finger []*DdosFingerprintRule `json:"finger,omitempty"`

    // ReflectUdpPort 反射攻击防护过滤的端口列表。
    ReflectUdpPort []*DdosReflectUdpPort `json:"reflectUdpPort,omitempty"`

    // TrafficControl 源限速配置。
    TrafficControl *DdosTrafficControl `json:"trafficControl,omitempty"`

    // Tags 创建DDoS时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

// DdosPolicyPort DDoS端口封禁规则。
type DdosPolicyPort struct {

    // Protocol 协议类型。
    // 只支持 `UDP` / `TCP` 两种协议。
    Protocol *string `json:"protocol,omitempty"`

    // SrcPortStart 源端口范围的起始值。
    SrcPortStart *int `json:"srcPortStart,omitempty"`

    // SrcPortEnd 源端口范围的结束值。
    SrcPortEnd *int `json:"srcPortEnd,omitempty"`

    // DstPortStart 目的端口范围的起始值。
    DstPortStart *int `json:"dstPortStart,omitempty"`

    // DstPortEnd 目的端口范围的结束值。
    DstPortEnd *int `json:"dstPortEnd,omitempty"`

    // Action 匹配后的动作。
    Action *string `json:"action,omitempty"`

}

// DdosFingerprintRule DDoS 指纹过滤的相关配置
type DdosFingerprintRule struct {

    // Protocol 设置指纹的协议。
    Protocol *string `json:"protocol,omitempty"`

    // SrcPortStart 指纹源端口的范围起始值。
    SrcPortStart *int `json:"srcPortStart,omitempty"`

    // SrcPortEnd 指纹源端口的范围结束值。
    SrcPortEnd *int `json:"srcPortEnd,omitempty"`

    // DstPortStart 指纹目的端口的范围起始值。
    DstPortStart *int `json:"dstPortStart,omitempty"`

    // DstPortEnd 指纹目的端口的范围结束值。
    DstPortEnd *int `json:"dstPortEnd,omitempty"`

    // MinPktLength 需要过滤出的最小包长。
    MinPktLength *int `json:"minPktLength,omitempty"`

    // MaxPktLength 需要过滤出的最大包长。
    MaxPktLength *int `json:"maxPktLength,omitempty"`

    // Offset 报文载荷特征的偏移量。
    // TCP/UDP payload的偏移。
    // 取值范围：0~1500。
    Offset *int `json:"offset,omitempty"`

    // MatchBytes 检测载荷。
    // 不含0x的16进制 小写 补足2位；填 * 表示匹配任意载荷。
    MatchBytes *string `json:"matchBytes,omitempty"`

    // Action 设置指纹匹配后的动作。
    Action *string `json:"action,omitempty"`

    // Priority 指纹规则优先级。
    // 取值范围：0~65535，值越小优先级越高。
    Priority *int `json:"priority,omitempty"`

}

// DdosReflectUdpPort DDoS 反射攻击相关信息。
type DdosReflectUdpPort struct {

    // Port 反射攻击防护过滤的端口。
    Port *int `json:"port,omitempty"`

}

// DdosTrafficControl DDoS源限速相关设置
type DdosTrafficControl struct {

    // BpsEnabled 是否开启bps限速。
    BpsEnabled *bool `json:"bpsEnabled,omitempty"`

    // Bps bps限速值。
    Bps *int64 `json:"bps,omitempty"`

    // PpsEnabled 是否开启pps限速。
    PpsEnabled *bool `json:"ppsEnabled,omitempty"`

    // Pps pps限速值。
    Pps *int64 `json:"pps,omitempty"`

    // SynBPSEnabled 是否开启sync bps限速。
    SynBPSEnabled *bool `json:"synBPSEnabled,omitempty"`

    // SynBPS syn bps限速值。
    SynBPS *int64 `json:"synBPS,omitempty"`

    // SynPPSEnabled 是否开启sync pps限速。
    SynPPSEnabled *bool `json:"synPPSEnabled,omitempty"`

    // SynPPS syn pps限速值。
    SynPPS *int64 `json:"synPPS,omitempty"`

}

type CreatePolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreatePolicyResponseParams `json:"response,omitempty"`

}

// CreatePolicyResponseParams 
type CreatePolicyResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PolicyId 防护策略ID。
    PolicyId *string `json:"policyId,omitempty"`

}

// DescribePolicysRequest 
type DescribePolicysRequest struct {
    *common.BaseRequest

    // PolicyIds 根据防护策略ID列表进行筛选。
    // 最大不能超过100个。
    PolicyIds []string `json:"policyIds,omitempty"`

    // PolicyName 根据防护策略名称过滤。
    // 该字段支持模糊搜索。
    PolicyName *string `json:"policyName,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribePolicysResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePolicysResponseParams `json:"response,omitempty"`

}

// DescribePolicysResponseParams 
type DescribePolicysResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 防护策略列表的数据。
    DataSet []*PolicyInfo `json:"dataSet,omitempty"`

}

// PolicyInfo 描述防护策略的信息。
type PolicyInfo struct {

    // PolicyId 防护策略唯一ID。
    PolicyId *string `json:"policyId,omitempty"`

    // PolicyName 防护策略名称。
    PolicyName *string `json:"policyName,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroupId 防护策略所属的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 防护策略所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // Tags 防护策略关联的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// DescribePolicyDetailRequest 
type DescribePolicyDetailRequest struct {
    *common.BaseRequest

    // PolicyId 防护策略ID。
    // 可通过调用 **DescribePolicys** 获取。
    PolicyId *string `json:"policyId,omitempty"`

}

type DescribePolicyDetailResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePolicyDetailResponseParams `json:"response,omitempty"`

}

// DescribePolicyDetailResponseParams 
type DescribePolicyDetailResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PolicyId 防护策略的ID。
    PolicyId *string `json:"policyId,omitempty"`

    // PolicyName 防护策略的名称。
    PolicyName *string `json:"policyName,omitempty"`

    // AttachmentIps 防护对象关联IP列表。
    AttachmentIps []string `json:"attachmentIps,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // BlackIps 黑名单IP列表。
    BlackIps []string `json:"blackIps,omitempty"`

    // WhiteIps 白名单IP列表。
    WhiteIps []string `json:"whiteIps,omitempty"`

    // BlackIpListExpireAt 黑名单超时时间。
    BlackIpListExpireAt *int `json:"blackIpListExpireAt,omitempty"`

    // BlockProtocols 开启的封禁协议。
    // 不能同时开启UDP和TCP。
    BlockProtocols []string `json:"blockProtocols,omitempty"`

    // Ports 端口封禁。
    Ports []*DdosPolicyPort `json:"ports,omitempty"`

    // BlockRegions 封禁的区域。
    BlockRegions []string `json:"blockRegions,omitempty"`

    // ReflectUdpPort 反射攻击防护过滤的端口列表。
    ReflectUdpPort []*DdosReflectUdpPort `json:"reflectUdpPort,omitempty"`

    // TrafficControl 源限速配置。
    TrafficControl *DdosTrafficControl `json:"trafficControl,omitempty"`

    // FingerPrintRules 指纹过滤相关配置。
    FingerPrintRules []*DdosFingerprintRule `json:"fingerPrintRules,omitempty"`

}

// ModifyPolicyRequest 
type ModifyPolicyRequest struct {
    *common.BaseRequest

    // PolicyId 防护策略ID。
    // 可通过调用 **DescribePolicys** 获取。
    PolicyId *string `json:"policyId,omitempty"`

    // PolicyName 防护策略的名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    // 且必须以数字或字母开头和结尾。
    PolicyName *string `json:"policyName,omitempty"`

    // ConfigType 配置类型。
    ConfigType *string `json:"configType,omitempty"`

    // BlackIpList 黑名单列表。
    BlackIpList []string `json:"blackIpList,omitempty"`

    // WhiteIpList 白名单列表。
    WhiteIpList []string `json:"whiteIpList,omitempty"`

    // IpBlackTimeout 黑名单超时时间, 单位:分钟。
    IpBlackTimeout *int `json:"ipBlackTimeout,omitempty"`

    // Ports 端口封禁, 支持TCP和UDP。
    Ports []*DdosPolicyPort `json:"ports,omitempty"`

    // BlockProtocol 开启的封禁协议。
    // 不能同时开启UDP和TCP。
    BlockProtocol []string `json:"blockProtocol,omitempty"`

    // BlockRegions 封禁的区域。
    BlockRegions []string `json:"blockRegions,omitempty"`

    // Finger 指纹过滤相关配置。
    Finger []*DdosFingerprintRule `json:"finger,omitempty"`

    // ReflectUdpPort 反射攻击防护过滤的端口列表。
    ReflectUdpPort []*DdosReflectUdpPort `json:"reflectUdpPort,omitempty"`

    // TrafficControl 源限速配置。
    TrafficControl *DdosTrafficControl `json:"trafficControl,omitempty"`

    // Tags 创建DDoS时关联的标签。
    // 注意：·关联`标签键`不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type ModifyPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AttachToPolicyRequest 
type AttachToPolicyRequest struct {
    *common.BaseRequest

    // PolicyId 防护策略ID。
    // 可通过调用 **DescribePolicys** 获取。
    PolicyId *string `json:"policyId,omitempty"`

    // Ipv4IdList 防护对象列表。
    Ipv4IdList []string `json:"ipv4IdList,omitempty"`

}

type AttachToPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DetachFromPolicyRequest 
type DetachFromPolicyRequest struct {
    *common.BaseRequest

    // PolicyId 防护策略ID。
    // 可通过调用 **DescribePolicys** 获取。
    PolicyId *string `json:"policyId,omitempty"`

    // Ipv4IdList 防护对象列表。
    Ipv4IdList []string `json:"ipv4IdList,omitempty"`

}

type DetachFromPolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

type DescribePolicyRegionsRequest struct {
    *common.BaseRequest

}

type DescribePolicyRegionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePolicyRegionsResponseParams `json:"response,omitempty"`

}

// DescribePolicyRegionsResponseParams 
type DescribePolicyRegionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Regions 区域可选列表。
    Regions []*PolicyRegion `json:"regions,omitempty"`

}

// PolicyRegion 区域的基本信息。
type PolicyRegion struct {

    // RegionId 区域ID。
    RegionId *string `json:"regionId,omitempty"`

    // RegionName 国家名称。
    RegionName *string `json:"regionName,omitempty"`

    // AreaName 地域名称。
    AreaName *string `json:"areaName,omitempty"`

}

type DescribeReflectUdpPortOptionsRequest struct {
    *common.BaseRequest

}

type DescribeReflectUdpPortOptionsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeReflectUdpPortOptionsResponseParams `json:"response,omitempty"`

}

// DescribeReflectUdpPortOptionsResponseParams 
type DescribeReflectUdpPortOptionsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ReflectUdpPorts 默认UDP反射源端口列表。
    ReflectUdpPorts []*ReflectUdpPortPolicy `json:"reflectUdpPorts,omitempty"`

}

// ReflectUdpPortPolicy UDP反射源端口
type ReflectUdpPortPolicy struct {

    // Name 反射攻击类型。
    Name *string `json:"name,omitempty"`

    // Port 反射源端口。
    Port *int `json:"port,omitempty"`

}

// DeletePolicyRequest 
type DeletePolicyRequest struct {
    *common.BaseRequest

    // PolicyId 防护策略ID。
    // 可通过调用 **DescribePolicys** 获取。
    PolicyId *string `json:"policyId,omitempty"`

}

type DeletePolicyResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeDDosEventDetailRequest 
type DescribeDDosEventDetailRequest struct {
    *common.BaseRequest

    // EventId 攻击事件唯一ID。
    EventId *string `json:"eventId,omitempty"`

    // RegionId 区域节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

}

type DescribeDDosEventDetailResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDDosEventDetailResponseParams `json:"response,omitempty"`

}

// DescribeDDosEventDetailResponseParams 
type DescribeDDosEventDetailResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // EventId 攻击事件唯一ID。
    EventId *string `json:"eventId,omitempty"`

    // Status 攻击状态。
    Status *string `json:"status,omitempty"`

    // Type 攻击类型。
    Type *string `json:"type,omitempty"`

    // IpAddress 被攻击的IP。
    IpAddress *string `json:"ipAddress,omitempty"`

    // Protecting IP是否正在防护中。
    Protecting *bool `json:"protecting,omitempty"`

    // StartTime 攻击开始时间。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 攻击结束时间。
    EndTime *string `json:"endTime,omitempty"`

    // EndBlackholeTime 从黑洞解封时间。
    EndBlackholeTime *string `json:"endBlackholeTime,omitempty"`

    // AttackBandwidthMax 攻击带宽峰值。
    // 单位bps。
    AttackBandwidthMax *float64 `json:"attackBandwidthMax,omitempty"`

    // ProtectedBandwidthMax 防护带宽峰值。
    // 单位bps。
    ProtectedBandwidthMax *float64 `json:"protectedBandwidthMax,omitempty"`

    // AttackPackageMax 攻击峰值包速率。
    // 单位pps。
    AttackPackageMax *float64 `json:"attackPackageMax,omitempty"`

    // ProtectedPackageMax 防护峰值包速率。
    // 单位pps。
    ProtectedPackageMax *float64 `json:"protectedPackageMax,omitempty"`

    // SourceIp 攻击来源IP。
    SourceIp []string `json:"sourceIp,omitempty"`

    // SourcePort 攻击来源端口。
    SourcePort []*TopPort `json:"sourcePort,omitempty"`

    // DesertionPort 攻击目标端口。
    DesertionPort []*TopPort `json:"desertionPort,omitempty"`

}

// TopPort 攻击端口。
type TopPort struct {

    // Protocol 攻击流量的协议。
    Protocol *string `json:"protocol,omitempty"`

    // Port 端口号。
    Port *int `json:"port,omitempty"`

}

// DescribeDDosAllEventListRequest 
type DescribeDDosAllEventListRequest struct {
    *common.BaseRequest

    // Status 攻击状态。
    Status *string `json:"status,omitempty"`

    // IpAddress 被攻击的IP。
    IpAddress *string `json:"ipAddress,omitempty"`

    // StartTime 攻击开始时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 攻击结束时间。
    // 时间格式：yyyy-MM-ddTHH:mm:ssZ。
    EndTime *string `json:"endTime,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeDDosAllEventListResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeDDosAllEventListResponseParams `json:"response,omitempty"`

}

// DescribeDDosAllEventListResponseParams 
type DescribeDDosAllEventListResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 攻击事件列表的数据。
    DataSet []*AttackEventInfo `json:"dataSet,omitempty"`

}

// AttackEventInfo 攻击事件的信息。
type AttackEventInfo struct {

    // EventId 攻击事件唯一ID。
    EventId *string `json:"eventId,omitempty"`

    // Status 攻击状态。
    Status *string `json:"status,omitempty"`

    // IpAddress 被攻击的IP。
    IpAddress *string `json:"ipAddress,omitempty"`

    // Protecting IP是否正在防护中。
    Protecting *bool `json:"protecting,omitempty"`

    // StartTime 攻击开始时间。
    StartTime *string `json:"startTime,omitempty"`

    // EndTime 攻击结束时间。
    EndTime *string `json:"endTime,omitempty"`

    // EndBlackholeTime 从黑洞解封时间。
    EndBlackholeTime *string `json:"endBlackholeTime,omitempty"`

    // AttackBandwidthMax 攻击峰值流量。
    // 单位bps。
    AttackBandwidthMax *float64 `json:"attackBandwidthMax,omitempty"`

    // AttackPackageMax 攻击峰值包量。
    // 单位pps。
    AttackPackageMax *float64 `json:"attackPackageMax,omitempty"`

    // RegionId 事件发生所在区域ID。
    RegionId *string `json:"regionId,omitempty"`

}

// DescribeSecurityGroupsRequest 
type DescribeSecurityGroupsRequest struct {
    *common.BaseRequest

    // SecurityGroupIds 根据安全组ID列表筛选。
    SecurityGroupIds []string `json:"securityGroupIds,omitempty"`

    // SecurityGroupName 根据安全组名称筛选。
    // 支持模糊搜索。
    SecurityGroupName *string `json:"securityGroupName,omitempty"`

    // IsDefault 根据是否为默认安全组筛选。
    // 不传时不限。
    IsDefault *bool `json:"isDefault,omitempty"`

    // PageSize 返回的分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeSecurityGroupsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeSecurityGroupsResponseParams `json:"response,omitempty"`

}

// DescribeSecurityGroupsResponseParams 
type DescribeSecurityGroupsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 安全组的结果数据。
    DataSet []*SecurityGroupInfo `json:"dataSet,omitempty"`

}

// SecurityGroupInfo 描述安全组的基本信息。
type SecurityGroupInfo struct {

    // SecurityGroupId 安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // SecurityGroupName 安全组名称。
    SecurityGroupName *string `json:"securityGroupName,omitempty"`

    // Scope 范围。
    // 目前只有全球范围(`Global`)。
    Scope *string `json:"scope,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // VpcIds 关联的VPC ID列表。
    VpcIds []string `json:"vpcIds,omitempty"`

    // IsDefault 是否是默认安全组。
    IsDefault *bool `json:"isDefault,omitempty"`

    // NicIdList 关联安全组的网卡ID列表。
    NicIdList []string `json:"nicIdList,omitempty"`

    // NatIdList 关联安全组的NAT网关ID列表。
    NatIdList []string `json:"natIdList,omitempty"`

    // LoadBalancerIdList 关联安全组的负载均衡ID列表。
    LoadBalancerIdList []string `json:"loadBalancerIdList,omitempty"`

    // HaVipIdList 关联安全组的高可用虚拟IP ID列表。
    HaVipIdList []string `json:"haVipIdList,omitempty"`

}

// CreateSecurityGroupRequest 
type CreateSecurityGroupRequest struct {
    *common.BaseRequest

    // Scope 范围。
    // 目前只支持`Global`。
    Scope *string `json:"scope,omitempty"`

    // SecurityGroupName 安全组名称。
    // 范围1到64个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    SecurityGroupName *string `json:"securityGroupName,omitempty"`

    // RuleInfos 安全组的规则。
    RuleInfos []*SecurityGroupRuleInfo `json:"ruleInfos,omitempty"`

}

// SecurityGroupRuleInfo 安全组规则信息。包括出入方向、端口范围、IP协议等信息。
type SecurityGroupRuleInfo struct {

    // Direction 规则方向。
    // `ingress`：入方向；`egress`：出方向。
    Direction *string `json:"direction,omitempty"`

    // Policy 访问权限。
    // `accept`：允许访问；`deny`：拒绝访问。
    Policy *string `json:"policy,omitempty"`

    // Priority 规则优先级。
    Priority *int `json:"priority,omitempty"`

    // IpProtocol 传输层协议，取值大小写敏感。
    // `tcp`：TCP协议；`udp`：UDP协议；`icmp`：ICMP协议；`all`：所有协议。
    IpProtocol *string `json:"ipProtocol,omitempty"`

    // PortRange 目的端开放的端口范围。
    // 协议为`tcp`或`udp`时，取值范围为1~65535；协议为`icmp`或`all`时，固定填-1。
    PortRange *string `json:"portRange,omitempty"`

    // CidrIp 源端IP地址范围。
    // 支持CIDR格式和IPv4格式。
    // 默认值：0.0.0.0/0。
    CidrIp *string `json:"cidrIp,omitempty"`

    // Desc 备注。
    // 长度不超过255个字符。
    Desc *string `json:"desc,omitempty"`

}

type CreateSecurityGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateSecurityGroupResponseParams `json:"response,omitempty"`

}

// CreateSecurityGroupResponseParams 
type CreateSecurityGroupResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // SecurityGroupId 创建的安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

// ModifySecurityGroupsAttributeRequest 
type ModifySecurityGroupsAttributeRequest struct {
    *common.BaseRequest

    // SecurityGroupName 安全组名称。
    // 范围2到63个字符。
    // 仅支持输入字母、数字、-和英文句点(.)。
    SecurityGroupName *string `json:"securityGroupName,omitempty"`

    // SecurityGroupIds 要操作的安全组ID列表。
    SecurityGroupIds []string `json:"securityGroupIds,omitempty"`

}

type ModifySecurityGroupsAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteSecurityGroupRequest 
type DeleteSecurityGroupRequest struct {
    *common.BaseRequest

    // SecurityGroupId 要删除的安全组ID。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type DeleteSecurityGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeSecurityGroupRuleRequest 
type DescribeSecurityGroupRuleRequest struct {
    *common.BaseRequest

    // SecurityGroupId 安全组ID。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type DescribeSecurityGroupRuleResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeSecurityGroupRuleResponseParams `json:"response,omitempty"`

}

// DescribeSecurityGroupRuleResponseParams 
type DescribeSecurityGroupRuleResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // IngressRuleList 入方向规则列表。
    IngressRuleList []*SecurityGroupRuleInfo `json:"ingressRuleList,omitempty"`

    // EgressRuleList 出方向规则列表。
    EgressRuleList []*SecurityGroupRuleInfo `json:"egressRuleList,omitempty"`

}

// ConfigureSecurityGroupRulesRequest 
type ConfigureSecurityGroupRulesRequest struct {
    *common.BaseRequest

    // SecurityGroupId 要配置的安全组ID。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // RuleInfos 需要配置的安全组规则列表。
    // 注意：配置为全量覆盖。
    RuleInfos []*SecurityGroupRuleInfo `json:"ruleInfos,omitempty"`

}

type ConfigureSecurityGroupRulesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssignSecurityGroupVpcRequest 
type AssignSecurityGroupVpcRequest struct {
    *common.BaseRequest

    // VpcId 要操作的VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

    // SecurityGroupId 要更换的目标安全组ID。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type AssignSecurityGroupVpcResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnAssignSecurityGroupVpcRequest 
type UnAssignSecurityGroupVpcRequest struct {
    *common.BaseRequest

    // VpcId 要解绑的VPC ID。
    // 可通过调用 **DescribeVpcs** 获取。
    VpcId *string `json:"vpcId,omitempty"`

}

type UnAssignSecurityGroupVpcResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreatePlacementGroupRequest 
type CreatePlacementGroupRequest struct {
    *common.BaseRequest

    // ZoneId 置放组所属可用区ID。
    // 置放组的管理范围为zone维度。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // Name 置放组名称。
    // 长度2到63个字符。
    // 必须以字母或数字开头和结尾，支持字母、数字、空格、连字符、斜杠、点号。
    Name *string `json:"name,omitempty"`

    // PartitionNum 置放组的分区数。
    // 最小是2。
    // 决定置放组最大可关联实例数。
    PartitionNum *int `json:"partitionNum,omitempty"`

    // Affinity 置放组的亲和度。
    // 取值范围为1到分区数向下取整除以2。
    // 不填时默认为分区数向下取整除以2。
    Affinity *int `json:"affinity,omitempty"`

    // ResourceGroupId 资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建置放组时关联的标签。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreatePlacementGroupResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreatePlacementGroupResponseParams `json:"response,omitempty"`

}

// CreatePlacementGroupResponseParams 
type CreatePlacementGroupResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // PlacementGroupId 创建成功的置放组ID。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

}

// ModifyPlacementGroupAttributesRequest 
type ModifyPlacementGroupAttributesRequest struct {
    *common.BaseRequest

    // PlacementGroupId 置放组ID。
    // 可通过调用 **DescribePlacementGroups** 获取。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

    // Name 置放组新名称。
    // 长度2到63个字符。
    // 必须以字母或数字开头和结尾，支持字母、数字、空格、连字符、斜杠、点号。
    Name *string `json:"name,omitempty"`

    // PartitionNum 置放组的分区数。
    // 取值范围为2到5。
    // 分区数只能调大，不能调小。
    // 若修改后的分区数或亲和度不满足当前实例分布状态，会拒绝修改。
    PartitionNum *int `json:"partitionNum,omitempty"`

    // Affinity 置放组的亲和度。
    // 取值范围为1到分区数向下取整除以2。
    Affinity *int `json:"affinity,omitempty"`

}

type ModifyPlacementGroupAttributesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribePlacementGroupsRequest 
type DescribePlacementGroupsRequest struct {
    *common.BaseRequest

    // PlacementGroupIds 根据置放组ID列表筛选。
    // 最多支持100个ID查询。
    PlacementGroupIds []string `json:"placementGroupIds,omitempty"`

    // Name 根据置放组名称筛选。
    // 支持模糊匹配。
    Name *string `json:"name,omitempty"`

    // ZoneId 根据置放组所属可用区筛选。
    // 可通过调用 **DescribeZones** 获取。
    ZoneId *string `json:"zoneId,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    PageNum *int `json:"pageNum,omitempty"`

    // ResourceGroupId 根据资源组ID筛选。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

}

type DescribePlacementGroupsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribePlacementGroupsResponseParams `json:"response,omitempty"`

}

// DescribePlacementGroupsResponseParams 
type DescribePlacementGroupsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 置放组结果集。
    DataSet []*PlacementGroupInfo `json:"dataSet,omitempty"`

}

// PlacementGroupInfo 描述置放组的详细信息。
type PlacementGroupInfo struct {

    // PlacementGroupId 置放组ID。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

    // Name 置放组名称。
    Name *string `json:"name,omitempty"`

    // ZoneId 置放组所属可用区ID。
    ZoneId *string `json:"zoneId,omitempty"`

    // PartitionNum 置放组的分区数。
    // 取值范围为2到5，决定置放组最大可关联实例数。
    PartitionNum *int `json:"partitionNum,omitempty"`

    // Affinity 置放组的亲和度。
    // 取值范围为1到分区数向下取整除以2。
    Affinity *int `json:"affinity,omitempty"`

    // InstanceCount 置放组内的实例数量。
    InstanceCount *int `json:"instanceCount,omitempty"`

    // InstanceIds 置放组内关联的实例ID列表。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // ConstraintStatus 置放组约束满足状态。
    ConstraintStatus *string `json:"constraintStatus,omitempty"`

    // CreateTime 置放组的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroup 置放组所属的资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 置放组的标签。
    Tags *Tags `json:"tags,omitempty"`

}

// DeletePlacementGroupsRequest 
type DeletePlacementGroupsRequest struct {
    *common.BaseRequest

    // PlacementGroupIds 要删除的置放组ID列表。
    // 可通过调用 **DescribePlacementGroups** 获取。
    PlacementGroupIds []string `json:"placementGroupIds,omitempty"`

}

type DeletePlacementGroupsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeletePlacementGroupsResponseParams `json:"response,omitempty"`

}

// DeletePlacementGroupsResponseParams 
type DeletePlacementGroupsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedPlacementGroupIds 删除失败的置放组ID列表。
    // 若全量成功则为空。
    FailedPlacementGroupIds []string `json:"failedPlacementGroupIds,omitempty"`

}

// ModifyInstancePlacementRequest 
type ModifyInstancePlacementRequest struct {
    *common.BaseRequest

    // InstanceId 实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

    // PlacementGroupId 置放组ID。
    // 为空表示从当前置放组移除。
    // 可通过调用 **DescribePlacementGroups** 获取。
    PlacementGroupId *string `json:"placementGroupId,omitempty"`

}

type ModifyInstancePlacementResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// CreateHaVipRequest 
type CreateHaVipRequest struct {
    *common.BaseRequest

    // SubnetId HaVip所属子网ID。
    // 可通过调用 **DescribeSubnets** 获取。
    SubnetId *string `json:"subnetId,omitempty"`

    // Name HaVip名称。
    // 长度1到64个字符。
    Name *string `json:"name,omitempty"`

    // IpAddress 指定HaVip的私网IP地址。
    // 必须在子网CIDR范围内，且不能是网关地址或已被占用的地址。
    // 不填时系统自动分配。
    IpAddress *string `json:"ipAddress,omitempty"`

    // SecurityGroupId 安全组ID。
    // 不填时使用VPC默认安全组。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // Tags 创建HaVip时关联的标签。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateHaVipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateHaVipResponseParams `json:"response,omitempty"`

}

// CreateHaVipResponseParams 
type CreateHaVipResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // HaVipId 高可用虚拟IP的ID。
    HaVipId *string `json:"haVipId,omitempty"`

}

// DescribeHaVipsRequest 
type DescribeHaVipsRequest struct {
    *common.BaseRequest

    // HaVipIds HaVip ID列表。
    // 最多支持100个ID查询。
    HaVipIds []string `json:"haVipIds,omitempty"`

    // Name HaVip名称，支持模糊查询。
    Name *string `json:"name,omitempty"`

    // RegionId 所在节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // VpcIds 所属VPC ID列表。
    VpcIds []string `json:"vpcIds,omitempty"`

    // SubnetIds 所属子网ID列表。
    SubnetIds []string `json:"subnetIds,omitempty"`

    // IpAddresses 私网IP地址列表。最多支持100个地址查询。
    IpAddresses []string `json:"ipAddresses,omitempty"`

    // InstanceIds 实例ID列表，返回绑定了指定实例的高可用虚拟IP。
    InstanceIds []string `json:"instanceIds,omitempty"`

    // PageSize 分页大小。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 分页页码。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最多支持20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最多支持20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeHaVipsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeHaVipsResponseParams `json:"response,omitempty"`

}

// DescribeHaVipsResponseParams 
type DescribeHaVipsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet HaVip结果集。
    DataSet []*HaVipInfo `json:"dataSet,omitempty"`

}

// HaVipInfo 高可用虚拟IP信息。
type HaVipInfo struct {

    // HaVipId 高可用虚拟IP的ID。
    HaVipId *string `json:"haVipId,omitempty"`

    // Name 高可用虚拟IP名称。
    Name *string `json:"name,omitempty"`

    // RegionId HaVip所在节点的ID。
    RegionId *string `json:"regionId,omitempty"`

    // VpcId 所属VPC的ID。
    VpcId *string `json:"vpcId,omitempty"`

    // SubnetId 所属子网ID。
    SubnetId *string `json:"subnetId,omitempty"`

    // SecurityGroupId 安全组ID。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

    // IpAddress 高可用虚拟IP的私网IPv4地址。
    IpAddress *string `json:"ipAddress,omitempty"`

    // AssociatedInstances 关联的实例ID列表。
    AssociatedInstances []string `json:"associatedInstances,omitempty"`

    // MasterInstanceId 当前持有该VIP流量的主实例ID。未绑定实例或无主实例时为null。
    MasterInstanceId *string `json:"masterInstanceId,omitempty"`

    // AssociatedEips 绑定的弹性公网IP列表。未绑定时返回空列表。
    AssociatedEips []*HaVipEipAttachment `json:"associatedEips,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // Tags 标签列表。
    Tags *Tags `json:"tags,omitempty"`

}

// HaVipEipAttachment HaVip关联EIP信息。
type HaVipEipAttachment struct {

    // EipId 弹性公网IP的ID。
    EipId *string `json:"eipId,omitempty"`

    // EipAddress 弹性公网IP地址。
    EipAddress *string `json:"eipAddress,omitempty"`

}

// ModifyHaVipAttributeRequest 
type ModifyHaVipAttributeRequest struct {
    *common.BaseRequest

    // HaVipId 高可用虚拟IP的ID。
    // 可通过调用 **DescribeHaVips** 获取。
    HaVipId *string `json:"haVipId,omitempty"`

    // Name HaVip名称。
    // 长度1到64个字符。
    // name与securityGroupId至少提供一个。
    Name *string `json:"name,omitempty"`

    // SecurityGroupId 安全组ID。
    // 若设置，则将HaVip绑定的安全组修改为指定安全组。
    // name与securityGroupId至少提供一个。
    // 可通过调用 **DescribeSecurityGroups** 获取。
    SecurityGroupId *string `json:"securityGroupId,omitempty"`

}

type ModifyHaVipAttributeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteHaVipRequest 
type DeleteHaVipRequest struct {
    *common.BaseRequest

    // HaVipId 高可用虚拟IP的ID。
    // 可通过调用 **DescribeHaVips** 获取。
    HaVipId *string `json:"haVipId,omitempty"`

}

type DeleteHaVipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssociateHaVipRequest 
type AssociateHaVipRequest struct {
    *common.BaseRequest

    // HaVipId 高可用虚拟IP的ID。
    // 可通过调用 **DescribeHaVips** 获取。
    HaVipId *string `json:"haVipId,omitempty"`

    // InstanceId 要绑定的实例ID。
    // 实例网卡必须与HaVip处于同一子网。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type AssociateHaVipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnassociateHaVipRequest 
type UnassociateHaVipRequest struct {
    *common.BaseRequest

    // HaVipId 高可用虚拟IP的ID。
    // 可通过调用 **DescribeHaVips** 获取。
    HaVipId *string `json:"haVipId,omitempty"`

    // InstanceId 要解绑的实例ID。
    // 可通过调用 **DescribeInstances** 获取。
    InstanceId *string `json:"instanceId,omitempty"`

}

type UnassociateHaVipResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// AssignNetworkInterfaceIpv6Request 
type AssignNetworkInterfaceIpv6Request struct {
    *common.BaseRequest

    // NicId 要添加IPv6的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // SubnetIpv6CidrBlock IPv6地址的来源网段，必须是网卡所在子网的IPv6网段之一。
    // 如果不指定，将从子网的主网段分配。
    // 可通过调用 **DescribeSubnets** 的`ipv6CidrBlocks`获取。
    SubnetIpv6CidrBlock *string `json:"subnetIpv6CidrBlock,omitempty"`

    // Amount 要添加的IPv6数量。
    // 默认为1，单次最多50个。
    // 单张网卡的IPv6数量上限由实例规格决定。
    // 公网IPv6时，每个IPv6按相同的计费配置分别计费。
    Amount *int `json:"amount,omitempty"`

    // InternetChargeType 公网IPv6的网络计费方式。
    // 当子网的堆栈类型包括V6且为公网时，需要指定。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 公网IPv6的带宽限速。
    // 单位Mbps。
    // 当子网的堆栈类型包括V6且为公网时，需要指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // PackageSize 公网IPv6的流量包大小。
    // 单位为TB。
    // 值要求为0或0.1的倍数。
    // 当子网堆栈类型包含IPv6且为公网，且网络计费方式为流量计费（`ByTrafficPackage`）时，需要指定该参数。
    PackageSize *float64 `json:"packageSize,omitempty"`

    // ClusterId 公网IPv6所指定的共享带宽包ID。
    // 当子网堆栈类型包含IPv6且为公网，且网络计费方式为共享带宽包计费（`BandwidthCluster`）时，需要指定该参数。
    ClusterId *string `json:"clusterId,omitempty"`

    // RateLimitMode 限速模式。
    // 严格模式(`STRICT`)必须同时指定`bandwidth`。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type AssignNetworkInterfaceIpv6Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// UnassignNetworkInterfaceIpv6Request 
type UnassignNetworkInterfaceIpv6Request struct {
    *common.BaseRequest

    // NicId 要删除IPv6的网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

    // Ipv6CidrBlock 要删除的网卡IPv6 CIDR。
    // 不指定时删除网卡全部IPv6（堆栈类型为`IPv4_IPv6`的网卡随之降级为`IPv4`）；堆栈类型为`IPv6`的网卡必须指定，且不支持删除最后一个IPv6。
    // 可通过调用 **DescribeNetworkInterfaces** 的`ipv6CidrBlocks`获取。
    Ipv6CidrBlock *string `json:"ipv6CidrBlock,omitempty"`

}

type UnassignNetworkInterfaceIpv6Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyIpv6BandwidthRequest 
type ModifyIpv6BandwidthRequest struct {
    *common.BaseRequest

    // Ipv6Id IPv6唯一标识ID。
    // 可通过调用 **DescribeIpv6Addresses** 获取。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // Bandwidth 调整带宽限速的目标值。
    // 单位Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type ModifyIpv6BandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// ModifyIpv6TrafficPackageRequest 
type ModifyIpv6TrafficPackageRequest struct {
    *common.BaseRequest

    // Ipv6Id IPv6唯一标识ID。
    // 可通过调用 **DescribeIpv6Addresses** 获取。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // TrafficPackageSize 流量包大小，单位TB。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

}

type ModifyIpv6TrafficPackageResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DeleteIpv6AddressesRequest 
type DeleteIpv6AddressesRequest struct {
    *common.BaseRequest

    // Ipv6Ids 要删除的公网IPv6的ID列表。
    // 可通过调用 **DescribeIpv6Addresses** 获取。
    Ipv6Ids []string `json:"ipv6Ids,omitempty"`

}

type DeleteIpv6AddressesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DeleteIpv6AddressesResponseParams `json:"response,omitempty"`

}

// DeleteIpv6AddressesResponseParams 
type DeleteIpv6AddressesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // FailedIpv6Addresses 删除失败的公网IPv6详情列表。
    // 若全量成功则为空。
    FailedIpv6Addresses []*DeleteIpv6AddressesFailedItem `json:"failedIpv6Addresses,omitempty"`

}

// DeleteIpv6AddressesFailedItem 批量删除公网IPv6中单个失败项的详情。
type DeleteIpv6AddressesFailedItem struct {

    // Ipv6Id 删除失败的公网IPv6的ID。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // ErrorCode 错误码。
    ErrorCode *string `json:"errorCode,omitempty"`

    // ErrorMsg 错误消息。
    ErrorMsg *string `json:"errorMsg,omitempty"`

}

// InquiryPricePublicIpv6Request 
type InquiryPricePublicIpv6Request struct {
    *common.BaseRequest

    // RegionId 节点ID。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // PackageSize 流量包订购大小。
    // 单位为TB。
    PackageSize *float64 `json:"packageSize,omitempty"`

    // Bandwidth 公网出带宽上限。
    // 单位：Mbps。
    // 不同机型带宽上限范围不一致，具体限制详见购买网络带宽。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // Amount 询价的公网IPv6数量。
    // 价格按数量累计。
    Amount *int `json:"amount,omitempty"`

}

type InquiryPricePublicIpv6Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPricePublicIpv6ResponseParams `json:"response,omitempty"`

}

// InquiryPricePublicIpv6ResponseParams 
type InquiryPricePublicIpv6ResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // BandwidthPrice 带宽的价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

}

// InquiryPriceModifyIpv6BandwidthRequest 
type InquiryPriceModifyIpv6BandwidthRequest struct {
    *common.BaseRequest

    // Ipv6Id 要操作的公网IPv6。
    // 可通过调用 **DescribeIpv6Addresses** 获取。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // Bandwidth 调整后的带宽上限。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

}

type InquiryPriceModifyIpv6BandwidthResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceModifyIpv6BandwidthResponseParams `json:"response,omitempty"`

}

// InquiryPriceModifyIpv6BandwidthResponseParams 
type InquiryPriceModifyIpv6BandwidthResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Ipv6Price 公网IPv6的保留价格。
    Ipv6Price *PriceItem `json:"ipv6Price,omitempty"`

    // BandwidthPrice 公网IPv6的带宽价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *Ipv6PreviousPrices `json:"previousPrices,omitempty"`

}

// Ipv6PreviousPrices 变更前各计费项当前生效的价格。
type Ipv6PreviousPrices struct {

    // Ipv6Price 变更前公网IPv6的保留价格。
    Ipv6Price *PriceItem `json:"ipv6Price,omitempty"`

    // BandwidthPrice 变更前公网IPv6的带宽价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

}

// InquiryPriceChangeIpv6InternetChargeTypeRequest 
type InquiryPriceChangeIpv6InternetChargeTypeRequest struct {
    *common.BaseRequest

    // Ipv6Id 要操作的公网IPv6。
    // 可通过调用 **DescribeIpv6Addresses** 获取。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // InternetChargeType 要变更的目标网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 带宽限速。
    // 单位：Mbps。
    // 网络计费方式为按带宽计费（`ByBandwidth`）时需指定。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // FlowPackage 流量包大小。
    // 单位：TB。
    // 网络计费方式为流量包计费（`ByTrafficPackage`）时需指定。
    FlowPackage *float64 `json:"flowPackage,omitempty"`

}

type InquiryPriceChangeIpv6InternetChargeTypeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *InquiryPriceChangeIpv6InternetChargeTypeResponseParams `json:"response,omitempty"`

}

// InquiryPriceChangeIpv6InternetChargeTypeResponseParams 
type InquiryPriceChangeIpv6InternetChargeTypeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Ipv6Price 公网IPv6的保留价格。
    Ipv6Price *PriceItem `json:"ipv6Price,omitempty"`

    // BandwidthPrice 公网IPv6的带宽价格。
    BandwidthPrice *PriceItem `json:"bandwidthPrice,omitempty"`

    // PreviousPrices 变更前各计费项当前生效的价格，字段与上方一一对应，用于对比出哪些计费项发生了调价。
    // 无订单时为null。
    PreviousPrices *Ipv6PreviousPrices `json:"previousPrices,omitempty"`

}

// ModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest 
type ModifyNetworkInterfacePublicIPv6BandwidthLimitModeRequest struct {
    *common.BaseRequest

    // Ipv6CidrId IPv6 CIDR的ID。
    // 可通过调用 **DescribeIpv6Cidrs** 获取。
    Ipv6CidrId *string `json:"ipv6CidrId,omitempty"`

    // RateLimitMode 新的限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

}

type ModifyNetworkInterfacePublicIPv6BandwidthLimitModeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeIpv6AddressesRequest 
type DescribeIpv6AddressesRequest struct {
    *common.BaseRequest

    // Ipv6Ids 按照公网IPv6的唯一ID过滤。
    // 最大不能超过100个。
    Ipv6Ids []string `json:"ipv6Ids,omitempty"`

    // RegionId 按照公网IPv6所属节点ID过滤。
    // 可通过调用 **DescribeRegions** 获取。
    RegionId *string `json:"regionId,omitempty"`

    // Ipv6Cidr 按照公网IPv6的CIDR地址段过滤，该字段支持模糊匹配。
    Ipv6Cidr *string `json:"ipv6Cidr,omitempty"`

    // Status 按照公网IPv6的状态过滤。
    Status *string `json:"status,omitempty"`

    // AssociatedIds 按照公网IPv6绑定的资源ID过滤。
    // 取值可以是网卡ID或负载均衡ID。
    AssociatedIds []string `json:"associatedIds,omitempty"`

    // ResourceGroupId 按照公网IPv6所属的资源组ID过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // PageSize 返回的分页大小。
    // 当未传递时，默认值为20。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 当未传递时，默认值为1。
    PageNum *int `json:"pageNum,omitempty"`

}

type DescribeIpv6AddressesResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeIpv6AddressesResponseParams `json:"response,omitempty"`

}

// DescribeIpv6AddressesResponseParams 
type DescribeIpv6AddressesResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 满足过滤条件的公网IPv6总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet 返回的公网IPv6列表。
    DataSet []*Ipv6AddressInfo `json:"dataSet,omitempty"`

}

// Ipv6AddressInfo 公网IPv6的基本信息，包括IPv6地址段、计费配置与归属关系。
type Ipv6AddressInfo struct {

    // Ipv6Id 公网IPv6的唯一ID。
    Ipv6Id *string `json:"ipv6Id,omitempty"`

    // RegionId 节点ID。
    RegionId *string `json:"regionId,omitempty"`

    // Status 公网IPv6的状态。
    Status *string `json:"status,omitempty"`

    // Ipv6Cidr 公网IPv6的地址段。
    Ipv6Cidr *string `json:"ipv6Cidr,omitempty"`

    // PrimaryIpv6Address 主IPv6地址。
    PrimaryIpv6Address *string `json:"primaryIpv6Address,omitempty"`

    // AssociatedId 公网IPv6绑定的资源ID。
    // 可能为网卡ID或负载均衡ID。
    AssociatedId *string `json:"associatedId,omitempty"`

    // AssociatedType 公网IPv6绑定的资源类型。
    AssociatedType *string `json:"associatedType,omitempty"`

    // NicId 公网IPv6绑定的网卡ID。
    // 当且仅当`associatedType`字段为`NIC`时有值。
    NicId *string `json:"nicId,omitempty"`

    // InstanceId 公网IPv6绑定的实例ID。
    // 当且仅当`associatedType`字段为`NIC`且该网卡已绑定实例时有值。
    InstanceId *string `json:"instanceId,omitempty"`

    // InternetChargeType 公网IPv6的网络计费方式。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth 公网IPv6的带宽限速。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // TrafficPackageSize 公网IPv6的流量包大小。
    // 单位：TB。
    // 仅当网络计费方式为流量包计费时可取到值。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // BandwidthCluster 关联的带宽组信息。
    // 仅当网络计费方式为共享带宽包计费时可取到值。
    BandwidthCluster *BandwidthClusterInfo `json:"bandwidthCluster,omitempty"`

    // ResourceGroupId 公网IPv6所属的资源组ID。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // ResourceGroupName 公网IPv6所属的资源组名称。
    ResourceGroupName *string `json:"resourceGroupName,omitempty"`

    // CreateTime 公网IPv6的创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // OperationInfo 公网IPv6的带宽、流量包操作状态。
    // 操作已完成时该字段为空。
    OperationInfo *OperationInfo `json:"operationInfo,omitempty"`

}

// DescribeNetworkInterfacePublicIPv6Request 
type DescribeNetworkInterfacePublicIPv6Request struct {
    *common.BaseRequest

    // NicId 网卡ID。
    // 可通过调用 **DescribeNetworkInterfaces** 获取。
    NicId *string `json:"nicId,omitempty"`

}

type DescribeNetworkInterfacePublicIPv6Response struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeNetworkInterfacePublicIPv6ResponseParams `json:"response,omitempty"`

}

// DescribeNetworkInterfacePublicIPv6ResponseParams 
type DescribeNetworkInterfacePublicIPv6ResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Address 公网IPv6信息。
    // 网卡如果没有公网IPv6,则取值为空。
    Address *PublicIpv6CidrAddress `json:"address,omitempty"`

}

// PublicIpv6CidrAddress 公网IPv6的基本信息。
type PublicIpv6CidrAddress struct {

    // Ipv6CidrId IPv6 CIDR的ID。
    Ipv6CidrId *string `json:"ipv6CidrId,omitempty"`

    // Ipv6Cidr IPv6 CIDR的地址。
    Ipv6Cidr *string `json:"ipv6Cidr,omitempty"`

    // PrimaryIpv6Address 网卡的主IPv6地址。
    PrimaryIpv6Address *string `json:"primaryIpv6Address,omitempty"`

    // InternetChargeType IPv6的网络计费类型。
    InternetChargeType *string `json:"internetChargeType,omitempty"`

    // Bandwidth IPv6的公网带宽限速。
    // 单位：Mbps。
    Bandwidth *int `json:"bandwidth,omitempty"`

    // RateLimitMode 限速模式。
    RateLimitMode *string `json:"rateLimitMode,omitempty"`

    // TrafficPackageSize IPv6的流量包大小。
    // 单位：TB。
    TrafficPackageSize *float64 `json:"trafficPackageSize,omitempty"`

    // BandwidthCluster 关联的带宽组信息。
    BandwidthCluster *BandwidthClusterInfo `json:"bandwidthCluster,omitempty"`

    // OperationInfo IPv6的带宽、流量包操作状态。
    OperationInfo *OperationInfo `json:"operationInfo,omitempty"`

}

type DescribeUsableByoAsnsRequest struct {
    *common.BaseRequest

}

type DescribeUsableByoAsnsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeUsableByoAsnsResponseParams `json:"response,omitempty"`

}

// DescribeUsableByoAsnsResponseParams 
type DescribeUsableByoAsnsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // Asns 可作为BYOIP起源ASN使用的ASN号列表。
    // 包含已通过归属验证的自带ASN，以及线下已授权给该账号的ASN。
    Asns []int64 `json:"asns,omitempty"`

}

// VerifyByoAsnRequest 
type VerifyByoAsnRequest struct {
    *common.BaseRequest

    // ByoAsnId 待校验的BYO ASN的ID。
    // 可通过调用 **DescribeByoAsns** 获取。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

}

type VerifyByoAsnResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *VerifyByoAsnResponseParams `json:"response,omitempty"`

}

// VerifyByoAsnResponseParams 
type VerifyByoAsnResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ByoAsnId BYO ASN的ID。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

    // Asn ASN号。
    Asn *int64 `json:"asn,omitempty"`

    // Status 校验后的状态。
    // `AVAILABLE`表示归属确认通过，该ASN已可用于创建BYOIP；仍为`VERIFYING`表示尚未检测到export声明，可稍后重试。
    Status *string `json:"status,omitempty"`

    // VerifyCode 校验码。
    // 需要客户将其写入RIR上该ASN的aut-num对象。
    VerifyCode *string `json:"verifyCode,omitempty"`

    // ExportDeclaration 完整的export声明语句。
    // 客户直接复制该语句写入RIR上该ASN的aut-num对象即可。
    ExportDeclaration *string `json:"exportDeclaration,omitempty"`

}

// RegenerateByoAsnVerifyCodeRequest 
type RegenerateByoAsnVerifyCodeRequest struct {
    *common.BaseRequest

    // ByoAsnId 待重新生成校验码的BYO ASN的ID。
    // 可通过调用 **DescribeByoAsns** 获取。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

}

type RegenerateByoAsnVerifyCodeResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *RegenerateByoAsnVerifyCodeResponseParams `json:"response,omitempty"`

}

// RegenerateByoAsnVerifyCodeResponseParams 
type RegenerateByoAsnVerifyCodeResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ByoAsnId BYO ASN的ID。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

    // Asn ASN号。
    Asn *int64 `json:"asn,omitempty"`

    // Status 重新生成校验码后的状态，回到`VERIFYING`。
    Status *string `json:"status,omitempty"`

    // VerifyCode 新的校验码。
    // 旧校验码立即失效，需要客户将新校验码写入RIR上该ASN的aut-num对象。
    VerifyCode *string `json:"verifyCode,omitempty"`

    // ExportDeclaration 完整的export声明语句。
    // 客户直接复制该语句更新RIR上该ASN的aut-num对象即可。
    ExportDeclaration *string `json:"exportDeclaration,omitempty"`

}

// CreateByoAsnRequest 
type CreateByoAsnRequest struct {
    *common.BaseRequest

    // Asn 待接入的公网ASN号。
    // 支持2字节与4字节ASN，取值范围1~4294967295。
    Asn *int64 `json:"asn,omitempty"`

    // ResourceGroupId 创建后BYO ASN所在的资源组ID。
    // 如不指定则放入默认资源组。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // Tags 创建BYO ASN时关联的标签。
    // 注意：关联「标签键」不能重复。
    Tags *TagAssociation `json:"tags,omitempty"`

}

type CreateByoAsnResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *CreateByoAsnResponseParams `json:"response,omitempty"`

}

// CreateByoAsnResponseParams 
type CreateByoAsnResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // ByoAsnId 新建BYO ASN的ID。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

    // Asn ASN号。
    Asn *int64 `json:"asn,omitempty"`

    // Status 当前状态。
    Status *string `json:"status,omitempty"`

    // VerifyCode 校验码。
    // 需要客户将其写入RIR上该ASN的aut-num对象。
    VerifyCode *string `json:"verifyCode,omitempty"`

    // ExportDeclaration 完整的export声明语句。
    // 客户直接复制该语句写入RIR上该ASN的aut-num对象即可。
    ExportDeclaration *string `json:"exportDeclaration,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

}

// DeleteByoAsnRequest 
type DeleteByoAsnRequest struct {
    *common.BaseRequest

    // ByoAsnId 待删除的BYO ASN的ID。
    // 可通过调用 **DescribeByoAsns** 获取。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

}

type DeleteByoAsnResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response struct {
		RequestId string `json:"requestId,omitempty"`
	} `json:"response,omitempty"`

}

// DescribeByoAsnsRequest 
type DescribeByoAsnsRequest struct {
    *common.BaseRequest

    // ByoAsnIds BYO ASN的ID列表。
    // 最多支持100个ID查询。
    ByoAsnIds []string `json:"byoAsnIds,omitempty"`

    // Asn 根据ASN号进行精确过滤。
    Asn *int64 `json:"asn,omitempty"`

    // Status 根据状态进行过滤。
    Status *string `json:"status,omitempty"`

    // Type 根据来源类型进行过滤。
    Type *string `json:"type,omitempty"`

    // ResourceGroupId 根据资源组ID进行过滤。
    ResourceGroupId *string `json:"resourceGroupId,omitempty"`

    // OrderBy 排序字段。
    // 未指定时按创建时间排序。
    OrderBy *string `json:"orderBy,omitempty"`

    // Direction 排序方向。
    // 未指定时为降序。
    Direction *string `json:"direction,omitempty"`

    // PageSize 返回的分页大小。
    // 默认为20，最大为1000。
    PageSize *int `json:"pageSize,omitempty"`

    // PageNum 返回的分页数。
    // 默认为1。
    PageNum *int `json:"pageNum,omitempty"`

    // TagKeys 根据标签键进行搜索。
    // 最长不得超过20个标签键。
    TagKeys []string `json:"tagKeys,omitempty"`

    // Tags 根据标签进行搜索。
    // 最长不得超过20个标签。
    Tags []*Tag `json:"tags,omitempty"`

}

type DescribeByoAsnsResponse struct {
    *common.BaseResponse

    RequestId *string `json:"requestId,omitempty"`

    Response *DescribeByoAsnsResponseParams `json:"response,omitempty"`

}

// DescribeByoAsnsResponseParams 
type DescribeByoAsnsResponseParams struct {

    RequestId *string `json:"requestId,omitempty"`

    // TotalCount 符合条件的数据总数。
    TotalCount *int `json:"totalCount,omitempty"`

    // DataSet BYO ASN结果集。
    DataSet []*ByoAsnInfo `json:"dataSet,omitempty"`

}

// ByoAsnInfo BYO ASN信息。
type ByoAsnInfo struct {

    // ByoAsnId BYO ASN的ID。
    ByoAsnId *string `json:"byoAsnId,omitempty"`

    // Asn ASN号。
    Asn *int64 `json:"asn,omitempty"`

    // Status 当前状态。
    Status *string `json:"status,omitempty"`

    // Type 来源类型。
    Type *string `json:"type,omitempty"`

    // VerifyCode 校验码。
    // 需要客户将其写入RIR上该ASN的aut-num对象。
    // 来源类型为`AUTHORIZED`时为空。
    VerifyCode *string `json:"verifyCode,omitempty"`

    // ExportDeclaration 完整的export声明语句。
    // 客户直接复制该语句写入RIR上该ASN的aut-num对象即可。
    // 来源类型为`AUTHORIZED`时为空。
    ExportDeclaration *string `json:"exportDeclaration,omitempty"`

    // Ipv4CidrCount 该ASN下已宣告的IPv4 CIDR数量。
    Ipv4CidrCount *int `json:"ipv4CidrCount,omitempty"`

    // Ipv6CidrCount 该ASN下已宣告的IPv6 CIDR数量。
    Ipv6CidrCount *int `json:"ipv6CidrCount,omitempty"`

    // CreateTime 创建时间。
    CreateTime *string `json:"createTime,omitempty"`

    // ResourceGroup 所属资源组信息。
    ResourceGroup *ResourceGroupInfo `json:"resourceGroup,omitempty"`

    // Tags 标签列表。
    Tags *Tags `json:"tags,omitempty"`

}

