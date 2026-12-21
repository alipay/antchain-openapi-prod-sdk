// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class SetenabledBlockchainBotIotsuccessExpertResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 专家插件ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 乐观修订号，从1开始
    @NameInMap("revision")
    @Validation(required = true)
    public String revision;

    // 是否启用
    @NameInMap("enabled")
    @Validation(required = true)
    public Boolean enabled;

    public static SetenabledBlockchainBotIotsuccessExpertResponse build(java.util.Map<String, ?> map) throws Exception {
        SetenabledBlockchainBotIotsuccessExpertResponse self = new SetenabledBlockchainBotIotsuccessExpertResponse();
        return TeaModel.build(map, self);
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setRevision(String revision) {
        this.revision = revision;
        return this;
    }
    public String getRevision() {
        return this.revision;
    }

    public SetenabledBlockchainBotIotsuccessExpertResponse setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

}
