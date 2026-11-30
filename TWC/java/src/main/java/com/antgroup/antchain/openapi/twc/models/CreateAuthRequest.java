// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CreateAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 机构账号ID，ATO 路径可不传（由来源商户建号解析）
    @NameInMap("organization_id")
    public String organizationId;

    // 企业名称
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 统一社会信用代码
    @NameInMap("id_number")
    @Validation(required = true)
    public String idNumber;

    // 法定代表人姓名，RSA解密后明文传入
    @NameInMap("legal_person")
    public String legalPerson;

    // 法定代表人证件号，RSA解密后明文传入
    @NameInMap("legal_person_id")
    public String legalPersonId;

    // 授权方式：ONLINE、OFFLINE
    @NameInMap("authorized_way")
    @Validation(required = true)
    public String authorizedWay;

    // 签署完成跳转地址，仅 ONLINE 生效
    @NameInMap("return_url")
    public String returnUrl;

    // 经办人实名流程ID，OFFLINE 时必填
    @NameInMap("user_flowid")
    public String userFlowid;

    // 来源租户ID，ATO 路径必填，TWC 直连留空
    @NameInMap("src_tenant_id")
    public String srcTenantId;

    // 来源商户统一社会信用代码，ATO 路径必填，TWC 直连留空
    @NameInMap("src_merchant_id")
    public String srcMerchantId;

    public static CreateAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateAuthRequest self = new CreateAuthRequest();
        return TeaModel.build(map, self);
    }

    public CreateAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateAuthRequest setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public CreateAuthRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public CreateAuthRequest setIdNumber(String idNumber) {
        this.idNumber = idNumber;
        return this;
    }
    public String getIdNumber() {
        return this.idNumber;
    }

    public CreateAuthRequest setLegalPerson(String legalPerson) {
        this.legalPerson = legalPerson;
        return this;
    }
    public String getLegalPerson() {
        return this.legalPerson;
    }

    public CreateAuthRequest setLegalPersonId(String legalPersonId) {
        this.legalPersonId = legalPersonId;
        return this;
    }
    public String getLegalPersonId() {
        return this.legalPersonId;
    }

    public CreateAuthRequest setAuthorizedWay(String authorizedWay) {
        this.authorizedWay = authorizedWay;
        return this;
    }
    public String getAuthorizedWay() {
        return this.authorizedWay;
    }

    public CreateAuthRequest setReturnUrl(String returnUrl) {
        this.returnUrl = returnUrl;
        return this;
    }
    public String getReturnUrl() {
        return this.returnUrl;
    }

    public CreateAuthRequest setUserFlowid(String userFlowid) {
        this.userFlowid = userFlowid;
        return this;
    }
    public String getUserFlowid() {
        return this.userFlowid;
    }

    public CreateAuthRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public CreateAuthRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
