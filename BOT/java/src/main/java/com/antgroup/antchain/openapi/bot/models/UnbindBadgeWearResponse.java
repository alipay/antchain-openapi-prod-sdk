// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class UnbindBadgeWearResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 员工退牌或管理员代退回执
    @NameInMap("data")
    public BadgeWearUnbindData data;

    public static UnbindBadgeWearResponse build(java.util.Map<String, ?> map) throws Exception {
        UnbindBadgeWearResponse self = new UnbindBadgeWearResponse();
        return TeaModel.build(map, self);
    }

    public UnbindBadgeWearResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public UnbindBadgeWearResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public UnbindBadgeWearResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public UnbindBadgeWearResponse setData(BadgeWearUnbindData data) {
        this.data = data;
        return this;
    }
    public BadgeWearUnbindData getData() {
        return this.data;
    }

}
