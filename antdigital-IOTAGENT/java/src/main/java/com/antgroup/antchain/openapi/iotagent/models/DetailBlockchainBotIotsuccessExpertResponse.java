// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class DetailBlockchainBotIotsuccessExpertResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 专家插件ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 专家名称
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 专家说明
    @NameInMap("description")
    @Validation(required = true)
    public String description;

    // 本轮召唤时注入主Agent的专家指令
    @NameInMap("instructions")
    @Validation(required = true)
    public String instructions;

    // 已授权Skill资产引用
    @NameInMap("skill_plugin_ids")
    @Validation(required = true)
    public java.util.List<String> skillPluginIds;

    // 已授权MCP资产引用
    @NameInMap("mcp_plugin_ids")
    @Validation(required = true)
    public java.util.List<String> mcpPluginIds;

    // 乐观修订号，从1开始
    @NameInMap("revision")
    @Validation(required = true)
    public String revision;

    // 是否可召唤
    @NameInMap("enabled")
    @Validation(required = true)
    public Boolean enabled;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    @NameInMap("availability")
    @Validation(required = true)
    public String availability;

    // 已授权Skill明细（名称与描述）
    @NameInMap("skills")
    @Validation(required = true)
    public java.util.List<OpenApiExpertAssetDetail> skills;

    // 已授权MCP明细（名称与描述）
    @NameInMap("mcps")
    @Validation(required = true)
    public java.util.List<OpenApiExpertAssetDetail> mcps;

    public static DetailBlockchainBotIotsuccessExpertResponse build(java.util.Map<String, ?> map) throws Exception {
        DetailBlockchainBotIotsuccessExpertResponse self = new DetailBlockchainBotIotsuccessExpertResponse();
        return TeaModel.build(map, self);
    }

    public DetailBlockchainBotIotsuccessExpertResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setInstructions(String instructions) {
        this.instructions = instructions;
        return this;
    }
    public String getInstructions() {
        return this.instructions;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setSkillPluginIds(java.util.List<String> skillPluginIds) {
        this.skillPluginIds = skillPluginIds;
        return this;
    }
    public java.util.List<String> getSkillPluginIds() {
        return this.skillPluginIds;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setMcpPluginIds(java.util.List<String> mcpPluginIds) {
        this.mcpPluginIds = mcpPluginIds;
        return this;
    }
    public java.util.List<String> getMcpPluginIds() {
        return this.mcpPluginIds;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setRevision(String revision) {
        this.revision = revision;
        return this;
    }
    public String getRevision() {
        return this.revision;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setAvailability(String availability) {
        this.availability = availability;
        return this;
    }
    public String getAvailability() {
        return this.availability;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setSkills(java.util.List<OpenApiExpertAssetDetail> skills) {
        this.skills = skills;
        return this;
    }
    public java.util.List<OpenApiExpertAssetDetail> getSkills() {
        return this.skills;
    }

    public DetailBlockchainBotIotsuccessExpertResponse setMcps(java.util.List<OpenApiExpertAssetDetail> mcps) {
        this.mcps = mcps;
        return this;
    }
    public java.util.List<OpenApiExpertAssetDetail> getMcps() {
        return this.mcps;
    }

}
