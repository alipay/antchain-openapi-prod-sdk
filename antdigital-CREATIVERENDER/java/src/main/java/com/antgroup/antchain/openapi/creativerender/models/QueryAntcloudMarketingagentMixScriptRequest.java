// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentMixScriptRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // mix.script.exec 或 mix.regenerate.exec 返回的脚本 task_id
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    public static QueryAntcloudMarketingagentMixScriptRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentMixScriptRequest self = new QueryAntcloudMarketingagentMixScriptRequest();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentMixScriptRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAntcloudMarketingagentMixScriptRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

}
