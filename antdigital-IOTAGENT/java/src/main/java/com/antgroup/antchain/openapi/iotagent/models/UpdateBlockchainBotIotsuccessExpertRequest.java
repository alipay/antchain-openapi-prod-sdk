// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UpdateBlockchainBotIotsuccessExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 专家插件ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 更新时携带的乐观修订号
    @NameInMap("expected_revision")
    @Validation(required = true)
    public String expectedRevision;

    // 专家名称
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 专家说明
    @NameInMap("description")
    public String description;

    // 本轮召唤时注入主Agent的专家指令
    @NameInMap("instructions")
    @Validation(required = true)
    public String instructions;

    // 已授权Skill资产引用，去重数组，允许为空
    @NameInMap("skill_plugin_ids")
    public java.util.List<String> skillPluginIds;

    // 已授权MCP资产引用，去重数组，允许为空
    @NameInMap("mcp_plugin_ids")
    public java.util.List<String> mcpPluginIds;

    public static UpdateBlockchainBotIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        UpdateBlockchainBotIotsuccessExpertRequest self = new UpdateBlockchainBotIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setExpectedRevision(String expectedRevision) {
        this.expectedRevision = expectedRevision;
        return this;
    }
    public String getExpectedRevision() {
        return this.expectedRevision;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setInstructions(String instructions) {
        this.instructions = instructions;
        return this;
    }
    public String getInstructions() {
        return this.instructions;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setSkillPluginIds(java.util.List<String> skillPluginIds) {
        this.skillPluginIds = skillPluginIds;
        return this;
    }
    public java.util.List<String> getSkillPluginIds() {
        return this.skillPluginIds;
    }

    public UpdateBlockchainBotIotsuccessExpertRequest setMcpPluginIds(java.util.List<String> mcpPluginIds) {
        this.mcpPluginIds = mcpPluginIds;
        return this;
    }
    public java.util.List<String> getMcpPluginIds() {
        return this.mcpPluginIds;
    }

}
