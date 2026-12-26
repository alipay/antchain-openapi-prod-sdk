// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class StatusBadgeSubtenantmemberResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 成员工牌授权状态操作结果
    @NameInMap("data")
    public BadgeSubtenantMemberOnboardData data;

    public static StatusBadgeSubtenantmemberResponse build(java.util.Map<String, ?> map) throws Exception {
        StatusBadgeSubtenantmemberResponse self = new StatusBadgeSubtenantmemberResponse();
        return TeaModel.build(map, self);
    }

    public StatusBadgeSubtenantmemberResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public StatusBadgeSubtenantmemberResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public StatusBadgeSubtenantmemberResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public StatusBadgeSubtenantmemberResponse setData(BadgeSubtenantMemberOnboardData data) {
        this.data = data;
        return this;
    }
    public BadgeSubtenantMemberOnboardData getData() {
        return this.data;
    }

}
