// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class CreateBlockchainBotIotsuccessExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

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

    public static CreateBlockchainBotIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateBlockchainBotIotsuccessExpertRequest self = new CreateBlockchainBotIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public CreateBlockchainBotIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setInstructions(String instructions) {
        this.instructions = instructions;
        return this;
    }
    public String getInstructions() {
        return this.instructions;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setSkillPluginIds(java.util.List<String> skillPluginIds) {
        this.skillPluginIds = skillPluginIds;
        return this;
    }
    public java.util.List<String> getSkillPluginIds() {
        return this.skillPluginIds;
    }

    public CreateBlockchainBotIotsuccessExpertRequest setMcpPluginIds(java.util.List<String> mcpPluginIds) {
        this.mcpPluginIds = mcpPluginIds;
        return this;
    }
    public java.util.List<String> getMcpPluginIds() {
        return this.mcpPluginIds;
    }

}
