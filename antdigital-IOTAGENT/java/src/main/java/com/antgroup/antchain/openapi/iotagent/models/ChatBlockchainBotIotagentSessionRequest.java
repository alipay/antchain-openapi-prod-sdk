// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ChatBlockchainBotIotagentSessionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 智能体ID；已有会话可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152 设备会话身份继承）
    @NameInMap("agent_id")
    public String agentId;

    // 会话id
    @NameInMap("session_id")
    @Validation(required = true)
    public String sessionId;

    // 用户ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
    @NameInMap("user_id")
    public String userId;

    // 会话类型；文本新建可省略，默认 text；不放宽非文本协议（I-0152）
    @NameInMap("type")
    public String type;

    // 问题（新建模式必填；携 resume 续接时互斥不传）
    @NameInMap("query")
    public String query;

    // 附件
    @NameInMap("attach_files")
    public java.util.List<FileInfo> attachFiles;

    // josn字符串
    @NameInMap("extra_params")
    public String extraParams;

    // 续接结构体 JSON（系分 §8.1.1）：{turnId 必填, afterSequence 可选, command 可选={type:DECIDE/ANSWER/CANCEL, expectedVersion, payload}}；payload 键 camelCase：DECIDE={interactionId,decision,scope} ANSWER={interactionId,answer} CANCEL={reason}
    @NameInMap("resume")
    public String resume;

    // 用户侧模型选择（§8.1.2）：本地模型目录稳定键（如 dtmaas/deepseek-flash），独立顶层参数唯一入口；仅新建 Turn 可传，省略沿默认配置，空/非法值拒绝；不得经 extra_params 携带
    @NameInMap("model_key")
    public String modelKey;

    // 用户侧思考等级选择（§8.1.2）：受控选项，须为选中模型目录声明 supported_efforts 内取值（model.list 返回），非法值拒绝；仅新建 Turn 可传，不得经 extra_params 携带
    @NameInMap("reasoning_effort")
    public String reasoningEffort;

    // 客户端工具定义（I-0152 第十一键）：OpenAI 风格 function 工具定义的 JSON 数组字符串；仅新建 Turn 可传，携 resume 时不得携带；省略或 [] 保持原授权工具链；非空与原授权插件工具增量合并，不能关闭或替换原工具；与原工具重名拒绝；extra_params 内出现 tools 作为执行配置将被拒绝
    @NameInMap("tools")
    public String tools;

    public static ChatBlockchainBotIotagentSessionRequest build(java.util.Map<String, ?> map) throws Exception {
        ChatBlockchainBotIotagentSessionRequest self = new ChatBlockchainBotIotagentSessionRequest();
        return TeaModel.build(map, self);
    }

    public ChatBlockchainBotIotagentSessionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ChatBlockchainBotIotagentSessionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ChatBlockchainBotIotagentSessionRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public ChatBlockchainBotIotagentSessionRequest setSessionId(String sessionId) {
        this.sessionId = sessionId;
        return this;
    }
    public String getSessionId() {
        return this.sessionId;
    }

    public ChatBlockchainBotIotagentSessionRequest setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

    public ChatBlockchainBotIotagentSessionRequest setType(String type) {
        this.type = type;
        return this;
    }
    public String getType() {
        return this.type;
    }

    public ChatBlockchainBotIotagentSessionRequest setQuery(String query) {
        this.query = query;
        return this;
    }
    public String getQuery() {
        return this.query;
    }

    public ChatBlockchainBotIotagentSessionRequest setAttachFiles(java.util.List<FileInfo> attachFiles) {
        this.attachFiles = attachFiles;
        return this;
    }
    public java.util.List<FileInfo> getAttachFiles() {
        return this.attachFiles;
    }

    public ChatBlockchainBotIotagentSessionRequest setExtraParams(String extraParams) {
        this.extraParams = extraParams;
        return this;
    }
    public String getExtraParams() {
        return this.extraParams;
    }

    public ChatBlockchainBotIotagentSessionRequest setResume(String resume) {
        this.resume = resume;
        return this;
    }
    public String getResume() {
        return this.resume;
    }

    public ChatBlockchainBotIotagentSessionRequest setModelKey(String modelKey) {
        this.modelKey = modelKey;
        return this;
    }
    public String getModelKey() {
        return this.modelKey;
    }

    public ChatBlockchainBotIotagentSessionRequest setReasoningEffort(String reasoningEffort) {
        this.reasoningEffort = reasoningEffort;
        return this;
    }
    public String getReasoningEffort() {
        return this.reasoningEffort;
    }

    public ChatBlockchainBotIotagentSessionRequest setTools(String tools) {
        this.tools = tools;
        return this;
    }
    public String getTools() {
        return this.tools;
    }

}
