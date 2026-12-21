// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotagentExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 智能体ID，须归属当前实例且非 Team
    @NameInMap("agent_id")
    @Validation(required = true)
    public String agentId;

    public static ListBlockchainBotIotagentExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotagentExpertRequest self = new ListBlockchainBotIotagentExpertRequest();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotagentExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBlockchainBotIotagentExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBlockchainBotIotagentExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public ListBlockchainBotIotagentExpertRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

}
