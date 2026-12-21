// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotsuccessExpertAssetResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 可纳入目标范围的资产摘要列表
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<OpenApiExpertAssetItem> items;

    // 总数
    @NameInMap("total")
    @Validation(required = true)
    public Long total;

    // 页码
    @NameInMap("page_num")
    @Validation(required = true)
    public Long pageNum;

    // 每页条数
    @NameInMap("page_size")
    @Validation(required = true)
    public Long pageSize;

    public static ListBlockchainBotIotsuccessExpertAssetResponse build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotsuccessExpertAssetResponse self = new ListBlockchainBotIotsuccessExpertAssetResponse();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setItems(java.util.List<OpenApiExpertAssetItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<OpenApiExpertAssetItem> getItems() {
        return this.items;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setTotal(Long total) {
        this.total = total;
        return this;
    }
    public Long getTotal() {
        return this.total;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setPageNum(Long pageNum) {
        this.pageNum = pageNum;
        return this;
    }
    public Long getPageNum() {
        return this.pageNum;
    }

    public ListBlockchainBotIotsuccessExpertAssetResponse setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}
