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
    @NameInMap("user_flow_id")
    public String userFlowId;

    // 支付宝刷脸链接，23小时内有效
    @NameInMap("original_url")
    public String originalUrl;

    // 机构账号
    @NameInMap("organization_id")
    public String organizationId;

    // 经办人账号
    @NameInMap("user_id")
    public String userId;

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

    public InitSilentauthRealnameResponse setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public InitSilentauthRealnameResponse setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

}
