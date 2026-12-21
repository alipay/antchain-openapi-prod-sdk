// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UnbindBlockchainBotIotagentAgentPluginResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 解绑成功标记，已解绑场景同样返回 true
    @NameInMap("unbound")
    @Validation(required = true)
    public Boolean unbound;

    public static UnbindBlockchainBotIotagentAgentPluginResponse build(java.util.Map<String, ?> map) throws Exception {
        UnbindBlockchainBotIotagentAgentPluginResponse self = new UnbindBlockchainBotIotagentAgentPluginResponse();
        return TeaModel.build(map, self);
    }

    public UnbindBlockchainBotIotagentAgentPluginResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public UnbindBlockchainBotIotagentAgentPluginResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public UnbindBlockchainBotIotagentAgentPluginResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public UnbindBlockchainBotIotagentAgentPluginResponse setUnbound(Boolean unbound) {
        this.unbound = unbound;
        return this;
    }
    public Boolean getUnbound() {
        return this.unbound;
    }

}
