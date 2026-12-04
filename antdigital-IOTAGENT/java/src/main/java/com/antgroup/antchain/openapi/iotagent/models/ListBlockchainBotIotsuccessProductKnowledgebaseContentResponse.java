// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 过滤后总条数
    @NameInMap("total")
    @Validation(required = true)
    public Long total;

    // 当前页码（从 1 起）
    @NameInMap("page_index")
    @Validation(required = true)
    public Long pageIndex;

    // 每页条数（最大 100）
    @NameInMap("page_size")
    @Validation(required = true)
    public Long pageSize;

    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<OpenApiKbDocumentInfo> items;

    public static ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse self = new ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setTotal(Long total) {
        this.total = total;
        return this;
    }
    public Long getTotal() {
        return this.total;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

    public ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse setItems(java.util.List<OpenApiKbDocumentInfo> items) {
        this.items = items;
        return this;
    }
    public java.util.List<OpenApiKbDocumentInfo> getItems() {
        return this.items;
    }

}
