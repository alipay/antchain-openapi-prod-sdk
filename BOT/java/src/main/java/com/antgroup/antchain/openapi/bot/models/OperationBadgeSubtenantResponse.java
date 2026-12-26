// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class OperationBadgeSubtenantResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 客户开通回执；只读，不触发续办。仅查询原应用、原根及原主体记录；READY 且 can_receive_devices=true 时可收设备
    @NameInMap("data")
    public BadgeSubtenantCreateData data;

    public static OperationBadgeSubtenantResponse build(java.util.Map<String, ?> map) throws Exception {
        OperationBadgeSubtenantResponse self = new OperationBadgeSubtenantResponse();
        return TeaModel.build(map, self);
    }

    public OperationBadgeSubtenantResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public OperationBadgeSubtenantResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public OperationBadgeSubtenantResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public OperationBadgeSubtenantResponse setData(BadgeSubtenantCreateData data) {
        this.data = data;
        return this;
    }
    public BadgeSubtenantCreateData getData() {
        return this.data;
    }

}
