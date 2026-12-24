// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ExecBlockchainBotUcAuthResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 个人会话凭据，2 小时有效
    @NameInMap("consumer_token")
    public String consumerToken;

    // 固定 "7200"
    @NameInMap("expires_in")
    public String expiresIn;

    // 是否本次首次开户
    @NameInMap("created")
    public Boolean created;

    public static ExecBlockchainBotUcAuthResponse build(java.util.Map<String, ?> map) throws Exception {
        ExecBlockchainBotUcAuthResponse self = new ExecBlockchainBotUcAuthResponse();
        return TeaModel.build(map, self);
    }

    public ExecBlockchainBotUcAuthResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ExecBlockchainBotUcAuthResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ExecBlockchainBotUcAuthResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ExecBlockchainBotUcAuthResponse setConsumerToken(String consumerToken) {
        this.consumerToken = consumerToken;
        return this;
    }
    public String getConsumerToken() {
        return this.consumerToken;
    }

    public ExecBlockchainBotUcAuthResponse setExpiresIn(String expiresIn) {
        this.expiresIn = expiresIn;
        return this;
    }
    public String getExpiresIn() {
        return this.expiresIn;
    }

    public ExecBlockchainBotUcAuthResponse setCreated(Boolean created) {
        this.created = created;
        return this;
    }
    public Boolean getCreated() {
        return this.created;
    }

}
