// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CreateSilentauthAccountRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 企业名称
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 统一社会信用代码
    @NameInMap("id_number")
    @Validation(required = true)
    public String idNumber;

    // 法定代表人姓名
    @NameInMap("legal_person")
    @Validation(required = true)
    public String legalPerson;

    // 法定代表人证件号
    @NameInMap("legal_person_id")
    @Validation(required = true)
    public String legalPersonId;

    // 来源租户ID，ATO 固定租户
    @NameInMap("src_tenant_id")
    @Validation(required = true)
    public String srcTenantId;

    // 来源商户统一社会信用代码
    @NameInMap("src_merchant_id")
    @Validation(required = true)
    public String srcMerchantId;

    public static CreateSilentauthAccountRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateSilentauthAccountRequest self = new CreateSilentauthAccountRequest();
        return TeaModel.build(map, self);
    }

    public CreateSilentauthAccountRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateSilentauthAccountRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateSilentauthAccountRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public CreateSilentauthAccountRequest setIdNumber(String idNumber) {
        this.idNumber = idNumber;
        return this;
    }
    public String getIdNumber() {
        return this.idNumber;
    }

    public CreateSilentauthAccountRequest setLegalPerson(String legalPerson) {
        this.legalPerson = legalPerson;
        return this;
    }
    public String getLegalPerson() {
        return this.legalPerson;
    }

    public CreateSilentauthAccountRequest setLegalPersonId(String legalPersonId) {
        this.legalPersonId = legalPersonId;
        return this;
    }
    public String getLegalPersonId() {
        return this.legalPersonId;
    }

    public CreateSilentauthAccountRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public CreateSilentauthAccountRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
