// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaServiceRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // Search 返回的稳定服务 ID，不接受服务名称或 Agent DID 替代
    @NameInMap("service_id")
    @Validation(required = true)
    public String serviceId;

    // 一个随机字符
    @NameInMap("nonce")
    @Validation(required = true)
    public String nonce;

    // agent身份id
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // agent签名使用的keyId
    @NameInMap("key_id")
    @Validation(required = true)
    public String keyId;

    // agent的key对nonce的签名结果
    @NameInMap("nonce_signature")
    @Validation(required = true)
    public String nonceSignature;

    public static QueryKyaServiceRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaServiceRequest self = new QueryKyaServiceRequest();
        return TeaModel.build(map, self);
    }

    public QueryKyaServiceRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryKyaServiceRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryKyaServiceRequest setServiceId(String serviceId) {
        this.serviceId = serviceId;
        return this;
    }
    public String getServiceId() {
        return this.serviceId;
    }

    public QueryKyaServiceRequest setNonce(String nonce) {
        this.nonce = nonce;
        return this;
    }
    public String getNonce() {
        return this.nonce;
    }

    public QueryKyaServiceRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public QueryKyaServiceRequest setKeyId(String keyId) {
        this.keyId = keyId;
        return this;
    }
    public String getKeyId() {
        return this.keyId;
    }

    public QueryKyaServiceRequest setNonceSignature(String nonceSignature) {
        this.nonceSignature = nonceSignature;
        return this;
    }
    public String getNonceSignature() {
        return this.nonceSignature;
    }

}
