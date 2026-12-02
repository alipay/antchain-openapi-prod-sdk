// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class PushKyaRequirementRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 设置要求的 Agent DID
    @NameInMap("agent_did")
    @Validation(required = true)
    public String agentDid;

    // 对端须通过的层级，至少包含 L1
    @NameInMap("required_levels")
    @Validation(required = true)
    public java.util.List<String> requiredLevels;

    public static PushKyaRequirementRequest build(java.util.Map<String, ?> map) throws Exception {
        PushKyaRequirementRequest self = new PushKyaRequirementRequest();
        return TeaModel.build(map, self);
    }

    public PushKyaRequirementRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushKyaRequirementRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PushKyaRequirementRequest setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public PushKyaRequirementRequest setRequiredLevels(java.util.List<String> requiredLevels) {
        this.requiredLevels = requiredLevels;
        return this;
    }
    public java.util.List<String> getRequiredLevels() {
        return this.requiredLevels;
    }

}
