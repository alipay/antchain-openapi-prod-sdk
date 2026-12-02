// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UsageBlockchainBotIotagentSessionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
    @NameInMap("agent_id")
    public String agentId;

    // 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
    @NameInMap("instance_id")
    public String instanceId;

    // 会话ID
    @NameInMap("session_id")
    @Validation(required = true)
    public String sessionId;

    // 页码，从1开始，默认1
    @NameInMap("page_index")
    @Validation(required = true)
    public Long pageIndex;

    // 每页数量，默认20
    @NameInMap("page_size")
    @Validation(required = true)
    public Long pageSize;

    public static UsageBlockchainBotIotagentSessionRequest build(java.util.Map<String, ?> map) throws Exception {
        UsageBlockchainBotIotagentSessionRequest self = new UsageBlockchainBotIotagentSessionRequest();
        return TeaModel.build(map, self);
    }

    public UsageBlockchainBotIotagentSessionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UsageBlockchainBotIotagentSessionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UsageBlockchainBotIotagentSessionRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public UsageBlockchainBotIotagentSessionRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public UsageBlockchainBotIotagentSessionRequest setSessionId(String sessionId) {
        this.sessionId = sessionId;
        return this;
    }
    public String getSessionId() {
        return this.sessionId;
    }

    public UsageBlockchainBotIotagentSessionRequest setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public UsageBlockchainBotIotagentSessionRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}
