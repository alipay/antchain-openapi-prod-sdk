// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class ExecAntcloudMarketingagentMixRegenerateRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 作为基底的脚本任务 ID；须为当前最新已完成脚本
    @NameInMap("script_task_id")
    @Validation(required = true)
    public String scriptTaskId;

    // all（全部重写）/ partial（局部重写）
    @NameInMap("regen_scope")
    @Validation(required = true)
    public String regenScope;

    // partial 时必填，从 1 开始、不可重复，且必须存在于脚本快照；all 时不能传
    @NameInMap("script_indexes")
    public java.util.List<Long> scriptIndexes;

    // 重写方向，例如“更强调价格优势，节奏更快”
    @NameInMap("optimization_direction")
    public String optimizationDirection;

    // 新的主题描述；不传沿用基底脚本的主题
    @NameInMap("prompt")
    public String prompt;

    public static ExecAntcloudMarketingagentMixRegenerateRequest build(java.util.Map<String, ?> map) throws Exception {
        ExecAntcloudMarketingagentMixRegenerateRequest self = new ExecAntcloudMarketingagentMixRegenerateRequest();
        return TeaModel.build(map, self);
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setScriptTaskId(String scriptTaskId) {
        this.scriptTaskId = scriptTaskId;
        return this;
    }
    public String getScriptTaskId() {
        return this.scriptTaskId;
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setRegenScope(String regenScope) {
        this.regenScope = regenScope;
        return this;
    }
    public String getRegenScope() {
        return this.regenScope;
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setScriptIndexes(java.util.List<Long> scriptIndexes) {
        this.scriptIndexes = scriptIndexes;
        return this;
    }
    public java.util.List<Long> getScriptIndexes() {
        return this.scriptIndexes;
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setOptimizationDirection(String optimizationDirection) {
        this.optimizationDirection = optimizationDirection;
        return this;
    }
    public String getOptimizationDirection() {
        return this.optimizationDirection;
    }

    public ExecAntcloudMarketingagentMixRegenerateRequest setPrompt(String prompt) {
        this.prompt = prompt;
        return this;
    }
    public String getPrompt() {
        return this.prompt;
    }

}
