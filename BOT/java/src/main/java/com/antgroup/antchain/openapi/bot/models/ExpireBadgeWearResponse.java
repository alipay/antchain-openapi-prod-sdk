// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ExpireBadgeWearResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 按离职截止时间批量退牌回执
    @NameInMap("data")
    public BadgeWearExpireData data;

    public static ExpireBadgeWearResponse build(java.util.Map<String, ?> map) throws Exception {
        ExpireBadgeWearResponse self = new ExpireBadgeWearResponse();
        return TeaModel.build(map, self);
    }

    public ExpireBadgeWearResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ExpireBadgeWearResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ExpireBadgeWearResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ExpireBadgeWearResponse setData(BadgeWearExpireData data) {
        this.data = data;
        return this;
    }
    public BadgeWearExpireData getData() {
        return this.data;
    }

}
