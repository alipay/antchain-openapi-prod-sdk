// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class PublishBlockchainBotUcAuthResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 验证码编号，登录时传入
    @NameInMap("sms_verification_id")
    public String smsVerificationId;

    // 验证码有效期，固定 "300"（秒）
    @NameInMap("expires_in")
    public String expiresIn;

    // string	重发冷却时间，固定 "60"（秒）
    @NameInMap("retry_after")
    public String retryAfter;

    public static PublishBlockchainBotUcAuthResponse build(java.util.Map<String, ?> map) throws Exception {
        PublishBlockchainBotUcAuthResponse self = new PublishBlockchainBotUcAuthResponse();
        return TeaModel.build(map, self);
    }

    public PublishBlockchainBotUcAuthResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public PublishBlockchainBotUcAuthResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public PublishBlockchainBotUcAuthResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public PublishBlockchainBotUcAuthResponse setSmsVerificationId(String smsVerificationId) {
        this.smsVerificationId = smsVerificationId;
        return this;
    }
    public String getSmsVerificationId() {
        return this.smsVerificationId;
    }

    public PublishBlockchainBotUcAuthResponse setExpiresIn(String expiresIn) {
        this.expiresIn = expiresIn;
        return this;
    }
    public String getExpiresIn() {
        return this.expiresIn;
    }

    public PublishBlockchainBotUcAuthResponse setRetryAfter(String retryAfter) {
        this.retryAfter = retryAfter;
        return this;
    }
    public String getRetryAfter() {
        return this.retryAfter;
    }

}
