// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.trade.models;

import com.aliyun.tea.*;

public class CancelRenewAutorenewResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 取消受理是否成功
    @NameInMap("canceled")
    public Boolean canceled;

    public static CancelRenewAutorenewResponse build(java.util.Map<String, ?> map) throws Exception {
        CancelRenewAutorenewResponse self = new CancelRenewAutorenewResponse();
        return TeaModel.build(map, self);
    }

    public CancelRenewAutorenewResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CancelRenewAutorenewResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CancelRenewAutorenewResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CancelRenewAutorenewResponse setCanceled(Boolean canceled) {
        this.canceled = canceled;
        return this;
    }
    public Boolean getCanceled() {
        return this.canceled;
    }

}
