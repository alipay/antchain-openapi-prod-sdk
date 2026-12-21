// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class CreateIotsuccessExpertRequest extends TeaModel {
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

    public static CreateIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateIotsuccessExpertRequest self = new CreateIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public CreateIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public CreateIotsuccessExpertRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public CreateIotsuccessExpertRequest setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public CreateIotsuccessExpertRequest setInstructions(String instructions) {
        this.instructions = instructions;
        return this;
    }
    public String getInstructions() {
        return this.instructions;
    }

    public CreateIotsuccessExpertRequest setSkillPluginIds(java.util.List<String> skillPluginIds) {
        this.skillPluginIds = skillPluginIds;
        return this;
    }
    public java.util.List<String> getSkillPluginIds() {
        return this.skillPluginIds;
    }

    public CreateIotsuccessExpertRequest setMcpPluginIds(java.util.List<String> mcpPluginIds) {
        this.mcpPluginIds = mcpPluginIds;
        return this;
    }
    public java.util.List<String> getMcpPluginIds() {
        return this.mcpPluginIds;
    }

}
