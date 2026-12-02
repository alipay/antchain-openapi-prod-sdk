// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaVcdetailRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // vcId
    @NameInMap("vc_id")
    @Validation(required = true)
    public String vcId;

    // 一个随机值
    @NameInMap("nonce")
    @Validation(required = true)
    public String nonce;

    // 发起者的did
    @NameInMap("did")
    @Validation(required = true)
    public String did;

    // 发起者did对应的密钥id
    @NameInMap("key_id")
    @Validation(required = true)
    public String keyId;

    // 发起者密钥对 nonce 的独立签名
    @NameInMap("nonce_signature")
    @Validation(required = true)
    public String nonceSignature;

    public static QueryKyaVcdetailRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaVcdetailRequest self = new QueryKyaVcdetailRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaVcdetailRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaVcdetailRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaVcdetailRequest setVcId(String vcId) {
        this.vcId = vcId;
        return this;
    }
    public String getVcId() {
        return this.vcId;
    }

    public QueryKyaVcdetailRequest setNonce(String nonce) {
        this.nonce = nonce;
        return this;
    }
    public String getNonce() {
        return this.nonce;
    }

    public QueryKyaVcdetailRequest setDid(String did) {
        this.did = did;
        return this;
    }
    public String getDid() {
        return this.did;
    }

    public QueryKyaVcdetailRequest setKeyId(String keyId) {
        this.keyId = keyId;
        return this;
    }
    public String getKeyId() {
        return this.keyId;
    }

    public QueryKyaVcdetailRequest setNonceSignature(String nonceSignature) {
        this.nonceSignature = nonceSignature;
        return this;
    }
    public String getNonceSignature() {
        return this.nonceSignature;
    }

}
