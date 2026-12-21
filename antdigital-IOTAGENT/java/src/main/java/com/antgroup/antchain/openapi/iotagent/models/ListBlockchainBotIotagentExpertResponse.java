// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotagentExpertResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 可选专家摘要列表（expert_id、name、description）
    @NameInMap("experts")
    @Validation(required = true)
    public java.util.List<ExpertCatalogItem> experts;

    public static ListBlockchainBotIotagentExpertResponse build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotagentExpertResponse self = new ListBlockchainBotIotagentExpertResponse();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotagentExpertResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ListBlockchainBotIotagentExpertResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ListBlockchainBotIotagentExpertResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ListBlockchainBotIotagentExpertResponse setExperts(java.util.List<ExpertCatalogItem> experts) {
        this.experts = experts;
        return this;
    }
    public java.util.List<ExpertCatalogItem> getExperts() {
        return this.experts;
    }

}
