// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UsageBlockchainBotIotagentSessionTurnRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
    @NameInMap("agent_id")
    public String agentId;

    // 会话ID
    @NameInMap("session_id")
    @Validation(required = true)
    public String sessionId;

    // 轮次ID（Chat 收流帧顶层 turnId）
    @NameInMap("turn_id")
    @Validation(required = true)
    public String turnId;

    public static UsageBlockchainBotIotagentSessionTurnRequest build(java.util.Map<String, ?> map) throws Exception {
        UsageBlockchainBotIotagentSessionTurnRequest self = new UsageBlockchainBotIotagentSessionTurnRequest();
        return TeaModel.build(map, self);
    }

    public UsageBlockchainBotIotagentSessionTurnRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UsageBlockchainBotIotagentSessionTurnRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UsageBlockchainBotIotagentSessionTurnRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public UsageBlockchainBotIotagentSessionTurnRequest setSessionId(String sessionId) {
        this.sessionId = sessionId;
        return this;
    }
    public String getSessionId() {
        return this.sessionId;
    }

    public UsageBlockchainBotIotagentSessionTurnRequest setTurnId(String turnId) {
        this.turnId = turnId;
        return this;
    }
    public String getTurnId() {
        return this.turnId;
    }

}
