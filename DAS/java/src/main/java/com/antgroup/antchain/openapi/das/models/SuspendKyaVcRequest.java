// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class SuspendKyaVcRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // vcId
    @NameInMap("vc_id")
    @Validation(required = true)
    public String vcId;

    // nonce随机值
    @NameInMap("nonce")
    @Validation(required = true)
    public String nonce;

    // 发起者密钥keyId
    @NameInMap("key_id")
    @Validation(required = true)
    public String keyId;

    // 发起者密钥对 nonce 的独立签名
    @NameInMap("nonce_signature")
    @Validation(required = true)
    public String nonceSignature;

    // 状态变更原因代码
    @NameInMap("reason")
    @Validation(required = true)
    public String reason;

    // 详细说明
    @NameInMap("reason_detail")
    public String reasonDetail;

    // 发行者did
    @NameInMap("did")
    @Validation(required = true)
    public String did;

    public static SuspendKyaVcRequest build(java.util.Map<String, ?> map) throws Exception {
        SuspendKyaVcRequest self = new SuspendKyaVcRequest();
        return TeaModel.build(map, self);
    }

    public SuspendKyaVcRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SuspendKyaVcRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SuspendKyaVcRequest setVcId(String vcId) {
        this.vcId = vcId;
        return this;
    }
    public String getVcId() {
        return this.vcId;
    }

    public SuspendKyaVcRequest setNonce(String nonce) {
        this.nonce = nonce;
        return this;
    }
    public String getNonce() {
        return this.nonce;
    }

    public SuspendKyaVcRequest setKeyId(String keyId) {
        this.keyId = keyId;
        return this;
    }
    public String getKeyId() {
        return this.keyId;
    }

    public SuspendKyaVcRequest setNonceSignature(String nonceSignature) {
        this.nonceSignature = nonceSignature;
        return this;
    }
    public String getNonceSignature() {
        return this.nonceSignature;
    }

    public SuspendKyaVcRequest setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

    public SuspendKyaVcRequest setReasonDetail(String reasonDetail) {
        this.reasonDetail = reasonDetail;
        return this;
    }
    public String getReasonDetail() {
        return this.reasonDetail;
    }

    public SuspendKyaVcRequest setDid(String did) {
        this.did = did;
        return this;
    }
    public String getDid() {
        return this.did;
    }

}
