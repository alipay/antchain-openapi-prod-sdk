// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DetailBadgeSubtenantResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 直属客户详情；status 为租户状态，设备接收资格以实时 can_receive_devices 为准
    @NameInMap("data")
    public BadgeSubtenantListItem data;

    public static DetailBadgeSubtenantResponse build(java.util.Map<String, ?> map) throws Exception {
        DetailBadgeSubtenantResponse self = new DetailBadgeSubtenantResponse();
        return TeaModel.build(map, self);
    }

    public DetailBadgeSubtenantResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public DetailBadgeSubtenantResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public DetailBadgeSubtenantResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public DetailBadgeSubtenantResponse setData(BadgeSubtenantListItem data) {
        this.data = data;
        return this;
    }
    public BadgeSubtenantListItem getData() {
        return this.data;
    }

}
