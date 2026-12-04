// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class RecordquerySilentauthAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 企业名称
    @NameInMap("name")
    public String name;

    // 统一社会信用代码
    @NameInMap("id_number")
    public String idNumber;

    // 法定代表人姓名（ATO已解密明文传入）
    @NameInMap("legal_person")
    public String legalPerson;

    // 法定代表人证件号（ATO已解密明文传入）
    @NameInMap("legal_person_id")
    public String legalPersonId;

    // 企业账号，twc直连商户必传
    @NameInMap("organization_id")
    public String organizationId;

    // 授权id
    @NameInMap("auth_id")
    public String authId;

    public static RecordquerySilentauthAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        RecordquerySilentauthAuthRequest self = new RecordquerySilentauthAuthRequest();
        return TeaModel.build(map, self);
    }

    public RecordquerySilentauthAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public RecordquerySilentauthAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public RecordquerySilentauthAuthRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public RecordquerySilentauthAuthRequest setIdNumber(String idNumber) {
        this.idNumber = idNumber;
        return this;
    }
    public String getIdNumber() {
        return this.idNumber;
    }

    public RecordquerySilentauthAuthRequest setLegalPerson(String legalPerson) {
        this.legalPerson = legalPerson;
        return this;
    }
    public String getLegalPerson() {
        return this.legalPerson;
    }

    public RecordquerySilentauthAuthRequest setLegalPersonId(String legalPersonId) {
        this.legalPersonId = legalPersonId;
        return this;
    }
    public String getLegalPersonId() {
        return this.legalPersonId;
    }

    public RecordquerySilentauthAuthRequest setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public RecordquerySilentauthAuthRequest setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

}
