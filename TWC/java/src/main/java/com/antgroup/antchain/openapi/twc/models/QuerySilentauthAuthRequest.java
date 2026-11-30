// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class QuerySilentauthAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 授权流程ID
    @NameInMap("auth_id")
    public String authId;

    // 机构账号ID，auth_id 为空时必传
    @NameInMap("organization_id")
    public String organizationId;

    // 企业名称
    @NameInMap("name")
    public String name;

    // 统一社会信用代码
    @NameInMap("id_number")
    public String idNumber;

    // 法定代表人姓名
    @NameInMap("legal_person")
    public String legalPerson;

    // 法定代表人证件号
    @NameInMap("legal_person_id")
    public String legalPersonId;

    // 来源租户ID，ATO 路径必填
    @NameInMap("src_tenant_id")
    public String srcTenantId;

    // 来源商户统一社会信用代码，ATO 路径必填
    @NameInMap("src_merchant_id")
    public String srcMerchantId;

    public static QuerySilentauthAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        QuerySilentauthAuthRequest self = new QuerySilentauthAuthRequest();
        return TeaModel.build(map, self);
    }

    public QuerySilentauthAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QuerySilentauthAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QuerySilentauthAuthRequest setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

    public QuerySilentauthAuthRequest setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public QuerySilentauthAuthRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public QuerySilentauthAuthRequest setIdNumber(String idNumber) {
        this.idNumber = idNumber;
        return this;
    }
    public String getIdNumber() {
        return this.idNumber;
    }

    public QuerySilentauthAuthRequest setLegalPerson(String legalPerson) {
        this.legalPerson = legalPerson;
        return this;
    }
    public String getLegalPerson() {
        return this.legalPerson;
    }

    public QuerySilentauthAuthRequest setLegalPersonId(String legalPersonId) {
        this.legalPersonId = legalPersonId;
        return this;
    }
    public String getLegalPersonId() {
        return this.legalPersonId;
    }

    public QuerySilentauthAuthRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public QuerySilentauthAuthRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
