// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class PushKyaRequirementResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // Agent DID
    @NameInMap("agent_did")
    public String agentDid;

    // 对端须通过的层级
    @NameInMap("required_levels")
    public java.util.List<String> requiredLevels;

    // 设置更新时间，RFC3339
    @NameInMap("updated_at")
    public String updatedAt;

    public static PushKyaRequirementResponse build(java.util.Map<String, ?> map) throws Exception {
        PushKyaRequirementResponse self = new PushKyaRequirementResponse();
        return TeaModel.build(map, self);
    }

    public PushKyaRequirementResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public PushKyaRequirementResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public PushKyaRequirementResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public PushKyaRequirementResponse setAgentDid(String agentDid) {
        this.agentDid = agentDid;
        return this;
    }
    public String getAgentDid() {
        return this.agentDid;
    }

    public PushKyaRequirementResponse setRequiredLevels(java.util.List<String> requiredLevels) {
        this.requiredLevels = requiredLevels;
        return this;
    }
    public java.util.List<String> getRequiredLevels() {
        return this.requiredLevels;
    }

    public PushKyaRequirementResponse setUpdatedAt(String updatedAt) {
        this.updatedAt = updatedAt;
        return this;
    }
    public String getUpdatedAt() {
        return this.updatedAt;
    }

}
