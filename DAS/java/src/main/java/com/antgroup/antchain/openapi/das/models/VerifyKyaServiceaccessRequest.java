// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class VerifyKyaServiceaccessRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 已入驻的目标服务 ID；需与调用方有权提供的服务一致。
    @NameInMap("service_id")
    @Validation(required = true)
    public String serviceId;

    // 本次请求的业务操作；须属于已登记服务且在 AAP 授权范围内。
    @NameInMap("operation")
    @Validation(required = true)
    public String operation;

    // Agent 发给 MCP 的原始签名请求，MCP 原样转交 KYA 核验。
    @NameInMap("agent_request")
    @Validation(required = true)
    public KyaServiceAccessAgentRequest agentRequest;

    public static VerifyKyaServiceaccessRequest build(java.util.Map<String, ?> map) throws Exception {
        VerifyKyaServiceaccessRequest self = new VerifyKyaServiceaccessRequest();
        return TeaModel.build(map, self);
    }

    public VerifyKyaServiceaccessRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public VerifyKyaServiceaccessRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public VerifyKyaServiceaccessRequest setServiceId(String serviceId) {
        this.serviceId = serviceId;
        return this;
    }
    public String getServiceId() {
        return this.serviceId;
    }

    public VerifyKyaServiceaccessRequest setOperation(String operation) {
        this.operation = operation;
        return this;
    }
    public String getOperation() {
        return this.operation;
    }

    public VerifyKyaServiceaccessRequest setAgentRequest(KyaServiceAccessAgentRequest agentRequest) {
        this.agentRequest = agentRequest;
        return this;
    }
    public KyaServiceAccessAgentRequest getAgentRequest() {
        return this.agentRequest;
    }

}
