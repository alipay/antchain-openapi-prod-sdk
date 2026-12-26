// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DetailBadgeWearoperationsResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 领退或离职回执；单台领退返回设备和版本，离职仅返回汇总。回执不代表当前授权
    @NameInMap("data")
    public BadgeWearOperationDetailData data;

    public static DetailBadgeWearoperationsResponse build(java.util.Map<String, ?> map) throws Exception {
        DetailBadgeWearoperationsResponse self = new DetailBadgeWearoperationsResponse();
        return TeaModel.build(map, self);
    }

    public DetailBadgeWearoperationsResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public DetailBadgeWearoperationsResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public DetailBadgeWearoperationsResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public DetailBadgeWearoperationsResponse setData(BadgeWearOperationDetailData data) {
        this.data = data;
        return this;
    }
    public BadgeWearOperationDetailData getData() {
        return this.data;
    }

}
