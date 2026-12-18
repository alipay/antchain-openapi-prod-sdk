// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentMixRenderRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // mix.render.exec 返回的渲染 task_id
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    public static QueryAntcloudMarketingagentMixRenderRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentMixRenderRequest self = new QueryAntcloudMarketingagentMixRenderRequest();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentMixRenderRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAntcloudMarketingagentMixRenderRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

}
