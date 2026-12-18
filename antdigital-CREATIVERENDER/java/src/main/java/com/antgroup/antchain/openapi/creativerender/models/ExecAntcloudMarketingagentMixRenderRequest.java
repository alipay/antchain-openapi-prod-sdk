// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class ExecAntcloudMarketingagentMixRenderRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 已完成的脚本任务 ID
    @NameInMap("script_task_id")
    @Validation(required = true)
    public String scriptTaskId;

    // 要出片的脚本序号，从 1 开始、不可重复且必须存在于脚本快照；不传为全量出片
    @NameInMap("script_indexes")
    public java.util.List<Long> scriptIndexes;

    public static ExecAntcloudMarketingagentMixRenderRequest build(java.util.Map<String, ?> map) throws Exception {
        ExecAntcloudMarketingagentMixRenderRequest self = new ExecAntcloudMarketingagentMixRenderRequest();
        return TeaModel.build(map, self);
    }

    public ExecAntcloudMarketingagentMixRenderRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ExecAntcloudMarketingagentMixRenderRequest setScriptTaskId(String scriptTaskId) {
        this.scriptTaskId = scriptTaskId;
        return this;
    }
    public String getScriptTaskId() {
        return this.scriptTaskId;
    }

    public ExecAntcloudMarketingagentMixRenderRequest setScriptIndexes(java.util.List<Long> scriptIndexes) {
        this.scriptIndexes = scriptIndexes;
        return this;
    }
    public java.util.List<Long> getScriptIndexes() {
        return this.scriptIndexes;
    }

}
