// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotagentTaskRequest extends TeaModel {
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

    public static ListBlockchainBotIotagentTaskRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotagentTaskRequest self = new ListBlockchainBotIotagentTaskRequest();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotagentTaskRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBlockchainBotIotagentTaskRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBlockchainBotIotagentTaskRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public ListBlockchainBotIotagentTaskRequest setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public ListBlockchainBotIotagentTaskRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}
