// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class InitSilentauthRealnameResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 实名认证流程ID，线下授权发起时作为 user_flowid 传入
    @NameInMap("user_flow_id")
    public String userFlowId;

    // 支付宝刷脸认证链接，23小时内有效
    @NameInMap("original_url")
    public String originalUrl;

    // 统一社会信用代码
    @NameInMap("merchant_id")
    public String merchantId;

    // 企业名
    @NameInMap("merchant_name")
    public String merchantName;

    public static InitSilentauthRealnameResponse build(java.util.Map<String, ?> map) throws Exception {
        InitSilentauthRealnameResponse self = new InitSilentauthRealnameResponse();
        return TeaModel.build(map, self);
    }

    public InitSilentauthRealnameResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public InitSilentauthRealnameResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public InitSilentauthRealnameResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public InitSilentauthRealnameResponse setUserFlowId(String userFlowId) {
        this.userFlowId = userFlowId;
        return this;
    }
    public String getUserFlowId() {
        return this.userFlowId;
    }

    public InitSilentauthRealnameResponse setOriginalUrl(String originalUrl) {
        this.originalUrl = originalUrl;
        return this;
    }
    public String getOriginalUrl() {
        return this.originalUrl;
    }

    public InitSilentauthRealnameResponse setMerchantId(String merchantId) {
        this.merchantId = merchantId;
        return this;
    }
    public String getMerchantId() {
        return this.merchantId;
    }

    public InitSilentauthRealnameResponse setMerchantName(String merchantName) {
        this.merchantName = merchantName;
        return this;
    }
    public String getMerchantName() {
        return this.merchantName;
    }

}
