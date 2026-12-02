// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class PublishDataResourcecatalogRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 数据资源id
    @NameInMap("resource_id")
    @Validation(required = true)
    public String resourceId;

    // 数据资源名称
    @NameInMap("resource_name")
    @Validation(required = true)
    public String resourceName;

    // 数据持有方主体名称
    @NameInMap("resource_owner")
    public String resourceOwner;

    // 联系人姓名
    @NameInMap("contact_name")
    public String contactName;

    // 联系方式
    @NameInMap("contact_info")
    public String contactInfo;

    // 资源摘要
    @NameInMap("resource_abstract")
    public String resourceAbstract;

    // 是否涉及个人信息
    // 
    //     ORIGINAL
    //     COLLECT
    //     TRANSACTION
    //     OTHER
    @NameInMap("data_set_source")
    public String dataSetSource;

    // 是否涉及个人信息
    @NameInMap("personal_information")
    public Boolean personalInformation;

    // 数据交付方式
    // 
    //     FILE
    //     STREAM
    //     API
    @NameInMap("data_delivery_method_type")
    public String dataDeliveryMethodType;

    // 
    //     PENDING
    //     REGISTERED
    // 
    //     CANCELLED
    @NameInMap("resource_status")
    public String resourceStatus;

    // 其他额外扩展信息
    @NameInMap("extend_info")
    public String extendInfo;

    // 数据集详情
    @NameInMap("data_set_meta_infos")
    public java.util.List<DataSetMetaInfo> dataSetMetaInfos;

    public static PublishDataResourcecatalogRequest build(java.util.Map<String, ?> map) throws Exception {
        PublishDataResourcecatalogRequest self = new PublishDataResourcecatalogRequest();
        return TeaModel.build(map, self);
    }

    public PublishDataResourcecatalogRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PublishDataResourcecatalogRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PublishDataResourcecatalogRequest setResourceId(String resourceId) {
        this.resourceId = resourceId;
        return this;
    }
    public String getResourceId() {
        return this.resourceId;
    }

    public PublishDataResourcecatalogRequest setResourceName(String resourceName) {
        this.resourceName = resourceName;
        return this;
    }
    public String getResourceName() {
        return this.resourceName;
    }

    public PublishDataResourcecatalogRequest setResourceOwner(String resourceOwner) {
        this.resourceOwner = resourceOwner;
        return this;
    }
    public String getResourceOwner() {
        return this.resourceOwner;
    }

    public PublishDataResourcecatalogRequest setContactName(String contactName) {
        this.contactName = contactName;
        return this;
    }
    public String getContactName() {
        return this.contactName;
    }

    public PublishDataResourcecatalogRequest setContactInfo(String contactInfo) {
        this.contactInfo = contactInfo;
        return this;
    }
    public String getContactInfo() {
        return this.contactInfo;
    }

    public PublishDataResourcecatalogRequest setResourceAbstract(String resourceAbstract) {
        this.resourceAbstract = resourceAbstract;
        return this;
    }
    public String getResourceAbstract() {
        return this.resourceAbstract;
    }

    public PublishDataResourcecatalogRequest setDataSetSource(String dataSetSource) {
        this.dataSetSource = dataSetSource;
        return this;
    }
    public String getDataSetSource() {
        return this.dataSetSource;
    }

    public PublishDataResourcecatalogRequest setPersonalInformation(Boolean personalInformation) {
        this.personalInformation = personalInformation;
        return this;
    }
    public Boolean getPersonalInformation() {
        return this.personalInformation;
    }

    public PublishDataResourcecatalogRequest setDataDeliveryMethodType(String dataDeliveryMethodType) {
        this.dataDeliveryMethodType = dataDeliveryMethodType;
        return this;
    }
    public String getDataDeliveryMethodType() {
        return this.dataDeliveryMethodType;
    }

    public PublishDataResourcecatalogRequest setResourceStatus(String resourceStatus) {
        this.resourceStatus = resourceStatus;
        return this;
    }
    public String getResourceStatus() {
        return this.resourceStatus;
    }

    public PublishDataResourcecatalogRequest setExtendInfo(String extendInfo) {
        this.extendInfo = extendInfo;
        return this;
    }
    public String getExtendInfo() {
        return this.extendInfo;
    }

    public PublishDataResourcecatalogRequest setDataSetMetaInfos(java.util.List<DataSetMetaInfo> dataSetMetaInfos) {
        this.dataSetMetaInfos = dataSetMetaInfos;
        return this;
    }
    public java.util.List<DataSetMetaInfo> getDataSetMetaInfos() {
        return this.dataSetMetaInfos;
    }

}
