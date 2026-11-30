// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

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

    // 实名认证流程ID
    @NameInMap("flow_id")
    public String flowId;

    // 支付宝刷脸链接，23小时内有效
    @NameInMap("original_url")
    public String originalUrl;

    // 链接失效时间，毫秒时间戳
    @NameInMap("expire")
    public Long expire;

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

    public InitSilentauthRealnameResponse setFlowId(String flowId) {
        this.flowId = flowId;
        return this;
    }
    public String getFlowId() {
        return this.flowId;
    }

    public InitSilentauthRealnameResponse setOriginalUrl(String originalUrl) {
        this.originalUrl = originalUrl;
        return this;
    }
    public String getOriginalUrl() {
        return this.originalUrl;
    }

    public InitSilentauthRealnameResponse setExpire(Long expire) {
        this.expire = expire;
        return this;
    }
    public Long getExpire() {
        return this.expire;
    }

}
