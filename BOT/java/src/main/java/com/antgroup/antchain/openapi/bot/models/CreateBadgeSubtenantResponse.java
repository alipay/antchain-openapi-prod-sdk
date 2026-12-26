// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class CreateBadgeSubtenantResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 客户开通或续办结果；仅 status=READY 且 can_receive_devices=true 时可接收设备。
    @NameInMap("data")
    public BadgeSubtenantCreateData data;

    public static CreateBadgeSubtenantResponse build(java.util.Map<String, ?> map) throws Exception {
        CreateBadgeSubtenantResponse self = new CreateBadgeSubtenantResponse();
        return TeaModel.build(map, self);
    }

    public CreateBadgeSubtenantResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CreateBadgeSubtenantResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CreateBadgeSubtenantResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CreateBadgeSubtenantResponse setData(BadgeSubtenantCreateData data) {
        this.data = data;
        return this;
    }
    public BadgeSubtenantCreateData getData() {
        return this.data;
    }

}
