// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaBindingRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // agent 的did
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // agent签名对应的keyId
    @NameInMap("key_id")
    @Validation(required = true)
    public String keyId;

    // agent签名的一个随机字符串
    @NameInMap("nonce")
    @Validation(required = true)
    public String nonce;

    // agent签名结果
    @NameInMap("nonce_signature")
    @Validation(required = true)
    public String nonceSignature;

    // 查询目标agent的did
    @NameInMap("target_agent_did")
    @Validation(required = true)
    public String targetAgentDid;

    public static QueryKyaBindingRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaBindingRequest self = new QueryKyaBindingRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaBindingRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaBindingRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaBindingRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public QueryKyaBindingRequest setKeyId(String keyId) {
        this.keyId = keyId;
        return this;
    }
    public String getKeyId() {
        return this.keyId;
    }

    public QueryKyaBindingRequest setNonce(String nonce) {
        this.nonce = nonce;
        return this;
    }
    public String getNonce() {
        return this.nonce;
    }

    public QueryKyaBindingRequest setNonceSignature(String nonceSignature) {
        this.nonceSignature = nonceSignature;
        return this;
    }
    public String getNonceSignature() {
        return this.nonceSignature;
    }

    public QueryKyaBindingRequest setTargetAgentDid(String targetAgentDid) {
        this.targetAgentDid = targetAgentDid;
        return this;
    }
    public String getTargetAgentDid() {
        return this.targetAgentDid;
    }

}
