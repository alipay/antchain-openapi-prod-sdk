// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentCreativeMaterialtemplateRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 模板上传接口 antcloud.marketingagent.creative.materialtemplate.push 受理视频 AI 解析后返回的任务 ID。仅原发起用户在同一租户下可查询。任务不存在、无权访问或来源不符时统一返回 NOT_FOUND。
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    public static QueryAntcloudMarketingagentCreativeMaterialtemplateRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentCreativeMaterialtemplateRequest self = new QueryAntcloudMarketingagentCreativeMaterialtemplateRequest();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

}
