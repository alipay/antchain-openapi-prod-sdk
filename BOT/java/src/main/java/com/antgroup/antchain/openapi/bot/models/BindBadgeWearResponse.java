// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BindBadgeWearResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 员工领取或管理员代绑成功回执
    @NameInMap("data")
    public BadgeWearBindData data;

    public static BindBadgeWearResponse build(java.util.Map<String, ?> map) throws Exception {
        BindBadgeWearResponse self = new BindBadgeWearResponse();
        return TeaModel.build(map, self);
    }

    public BindBadgeWearResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public BindBadgeWearResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public BindBadgeWearResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public BindBadgeWearResponse setData(BadgeWearBindData data) {
        this.data = data;
        return this;
    }
    public BadgeWearBindData getData() {
        return this.data;
    }

}
