// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ListIotagentTaskResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 过滤的 Agent ID（省略过滤时为空）
    @NameInMap("agent_id")
    public String agentId;

    // 任务总数
    @NameInMap("total")
    @Validation(required = true)
    public Long total;

    // 当前页码
    @NameInMap("page_index")
    @Validation(required = true)
    public Long pageIndex;

    // 每页条数
    @NameInMap("page_size")
    @Validation(required = true)
    public Long pageSize;

    // 当前页任务列表
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<OpenApiTaskItem> items;

    public static ListIotagentTaskResponse build(java.util.Map<String, ?> map) throws Exception {
        ListIotagentTaskResponse self = new ListIotagentTaskResponse();
        return TeaModel.build(map, self);
    }

    public ListIotagentTaskResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ListIotagentTaskResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ListIotagentTaskResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ListIotagentTaskResponse setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public ListIotagentTaskResponse setTotal(Long total) {
        this.total = total;
        return this;
    }
    public Long getTotal() {
        return this.total;
    }

    public ListIotagentTaskResponse setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public ListIotagentTaskResponse setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

    public ListIotagentTaskResponse setItems(java.util.List<OpenApiTaskItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<OpenApiTaskItem> getItems() {
        return this.items;
    }

}
