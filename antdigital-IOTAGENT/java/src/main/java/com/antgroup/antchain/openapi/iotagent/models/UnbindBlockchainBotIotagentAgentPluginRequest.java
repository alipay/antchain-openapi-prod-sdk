// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UnbindBlockchainBotIotagentAgentPluginRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 智能体ID
    @NameInMap("agent_id")
    @Validation(required = true)
    public String agentId;

    // 插件ID（SKILL/MCP 资产 ID）
    @NameInMap("plugin_id")
    @Validation(required = true)
    public String pluginId;

    public static UnbindBlockchainBotIotagentAgentPluginRequest build(java.util.Map<String, ?> map) throws Exception {
        UnbindBlockchainBotIotagentAgentPluginRequest self = new UnbindBlockchainBotIotagentAgentPluginRequest();
        return TeaModel.build(map, self);
    }

    public UnbindBlockchainBotIotagentAgentPluginRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UnbindBlockchainBotIotagentAgentPluginRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UnbindBlockchainBotIotagentAgentPluginRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public UnbindBlockchainBotIotagentAgentPluginRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public UnbindBlockchainBotIotagentAgentPluginRequest setPluginId(String pluginId) {
        this.pluginId = pluginId;
        return this;
    }
    public String getPluginId() {
        return this.pluginId;
    }

}
