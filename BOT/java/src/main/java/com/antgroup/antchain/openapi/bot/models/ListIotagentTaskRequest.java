// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ListIotagentTaskRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 按 Agent 过滤；省略查实例下全部任务
    @NameInMap("agent_id")
    public String agentId;

    // 页码，从 1 开始，默认 1
    @NameInMap("page_index")
    public Long pageIndex;

    // 每页条数，默认 10，上限 100
    @NameInMap("page_size")
    public Long pageSize;

    public static ListIotagentTaskRequest build(java.util.Map<String, ?> map) throws Exception {
        ListIotagentTaskRequest self = new ListIotagentTaskRequest();
        return TeaModel.build(map, self);
    }

    public ListIotagentTaskRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListIotagentTaskRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListIotagentTaskRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public ListIotagentTaskRequest setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public ListIotagentTaskRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}
