// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class PublishDataProductcatalogRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 数据样例
    @NameInMap("data_sample")
    public String dataSample;

    // 数据产品唯一id
    @NameInMap("product_id")
    @Validation(required = true)
    public String productId;

    // 备注信息
    @NameInMap("remark")
    public String remark;

    // 数据产品名称
    @NameInMap("product_name")
    @Validation(required = true)
    public String productName;

    // 其他额外扩展信息
    @NameInMap("extend_info")
    public String extendInfo;

    // 数据产品类型
    // DATASET
    // API
    // APP
    // REPORT
    // OTHER
    // 
    @NameInMap("provider_type")
    @Validation(required = true)
    public String providerType;

    // 数据覆盖时间，[a, b]表示从a到b，示例 ["2020-01-01", "2025-01-01"]
    @NameInMap("time_range")
    public java.util.List<String> timeRange;

    // 商业化信息
    @NameInMap("commercial_info")
    public DataAssetCommercialInfo commercialInfo;

    // 行业分类
    @NameInMap("industry")
    public java.util.List<String> industry;

    // SLA信息
    @NameInMap("sla_info")
    public DataAssetSlaInfo slaInfo;

    // 地域分类
    @NameInMap("product_region")
    public java.util.List<String> productRegion;

    // 数据集详情
    @NameInMap("data_set_meta_infos")
    public java.util.List<DataSetMetaInfo> dataSetMetaInfos;

    // 是否涉及个人信息
    @NameInMap("personal_information")
    public Boolean personalInformation;

    // 描述信息
    @NameInMap("description")
    public String description;

    // 数据交付方式 
    //  FILE
    // STREAM
    // API
    @NameInMap("data_delivery_method_type")
    public String dataDeliveryMethodType;

    // 数据产品在使用过程中的一些限制条件和范围
    @NameInMap("limitations")
    public String limitations;

    // 数据产品使用时是否要被关联的数据资源持有方授权
    //  NONE_REQUIRED
    // NEED_AUTHORIZATION
    // 
    @NameInMap("data_authed_type")
    public String dataAuthedType;

    // 数据主体
    // PERSONAL
    // ENTERPRISE
    // COMMON
    // OTHER
    @NameInMap("data_subject")
    public String dataSubject;

    // 数据规模，单位MB，不足1MB的按1MB计算
    @NameInMap("data_size")
    public Long dataSize;

    // 数据资源id标识码
    @NameInMap("resource_ids")
    public java.util.List<String> resourceIds;

    // 数据提供商信息
    @NameInMap("provider_info")
    public DataAssetProviderInfo providerInfo;

    public static PublishDataProductcatalogRequest build(java.util.Map<String, ?> map) throws Exception {
        PublishDataProductcatalogRequest self = new PublishDataProductcatalogRequest();
        return TeaModel.build(map, self);
    }

    public PublishDataProductcatalogRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PublishDataProductcatalogRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PublishDataProductcatalogRequest setDataSample(String dataSample) {
        this.dataSample = dataSample;
        return this;
    }
    public String getDataSample() {
        return this.dataSample;
    }

    public PublishDataProductcatalogRequest setProductId(String productId) {
        this.productId = productId;
        return this;
    }
    public String getProductId() {
        return this.productId;
    }

    public PublishDataProductcatalogRequest setRemark(String remark) {
        this.remark = remark;
        return this;
    }
    public String getRemark() {
        return this.remark;
    }

    public PublishDataProductcatalogRequest setProductName(String productName) {
        this.productName = productName;
        return this;
    }
    public String getProductName() {
        return this.productName;
    }

    public PublishDataProductcatalogRequest setExtendInfo(String extendInfo) {
        this.extendInfo = extendInfo;
        return this;
    }
    public String getExtendInfo() {
        return this.extendInfo;
    }

    public PublishDataProductcatalogRequest setProviderType(String providerType) {
        this.providerType = providerType;
        return this;
    }
    public String getProviderType() {
        return this.providerType;
    }

    public PublishDataProductcatalogRequest setTimeRange(java.util.List<String> timeRange) {
        this.timeRange = timeRange;
        return this;
    }
    public java.util.List<String> getTimeRange() {
        return this.timeRange;
    }

    public PublishDataProductcatalogRequest setCommercialInfo(DataAssetCommercialInfo commercialInfo) {
        this.commercialInfo = commercialInfo;
        return this;
    }
    public DataAssetCommercialInfo getCommercialInfo() {
        return this.commercialInfo;
    }

    public PublishDataProductcatalogRequest setIndustry(java.util.List<String> industry) {
        this.industry = industry;
        return this;
    }
    public java.util.List<String> getIndustry() {
        return this.industry;
    }

    public PublishDataProductcatalogRequest setSlaInfo(DataAssetSlaInfo slaInfo) {
        this.slaInfo = slaInfo;
        return this;
    }
    public DataAssetSlaInfo getSlaInfo() {
        return this.slaInfo;
    }

    public PublishDataProductcatalogRequest setProductRegion(java.util.List<String> productRegion) {
        this.productRegion = productRegion;
        return this;
    }
    public java.util.List<String> getProductRegion() {
        return this.productRegion;
    }

    public PublishDataProductcatalogRequest setDataSetMetaInfos(java.util.List<DataSetMetaInfo> dataSetMetaInfos) {
        this.dataSetMetaInfos = dataSetMetaInfos;
        return this;
    }
    public java.util.List<DataSetMetaInfo> getDataSetMetaInfos() {
        return this.dataSetMetaInfos;
    }

    public PublishDataProductcatalogRequest setPersonalInformation(Boolean personalInformation) {
        this.personalInformation = personalInformation;
        return this;
    }
    public Boolean getPersonalInformation() {
        return this.personalInformation;
    }

    public PublishDataProductcatalogRequest setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public PublishDataProductcatalogRequest setDataDeliveryMethodType(String dataDeliveryMethodType) {
        this.dataDeliveryMethodType = dataDeliveryMethodType;
        return this;
    }
    public String getDataDeliveryMethodType() {
        return this.dataDeliveryMethodType;
    }

    public PublishDataProductcatalogRequest setLimitations(String limitations) {
        this.limitations = limitations;
        return this;
    }
    public String getLimitations() {
        return this.limitations;
    }

    public PublishDataProductcatalogRequest setDataAuthedType(String dataAuthedType) {
        this.dataAuthedType = dataAuthedType;
        return this;
    }
    public String getDataAuthedType() {
        return this.dataAuthedType;
    }

    public PublishDataProductcatalogRequest setDataSubject(String dataSubject) {
        this.dataSubject = dataSubject;
        return this;
    }
    public String getDataSubject() {
        return this.dataSubject;
    }

    public PublishDataProductcatalogRequest setDataSize(Long dataSize) {
        this.dataSize = dataSize;
        return this;
    }
    public Long getDataSize() {
        return this.dataSize;
    }

    public PublishDataProductcatalogRequest setResourceIds(java.util.List<String> resourceIds) {
        this.resourceIds = resourceIds;
        return this;
    }
    public java.util.List<String> getResourceIds() {
        return this.resourceIds;
    }

    public PublishDataProductcatalogRequest setProviderInfo(DataAssetProviderInfo providerInfo) {
        this.providerInfo = providerInfo;
        return this;
    }
    public DataAssetProviderInfo getProviderInfo() {
        return this.providerInfo;
    }

}
