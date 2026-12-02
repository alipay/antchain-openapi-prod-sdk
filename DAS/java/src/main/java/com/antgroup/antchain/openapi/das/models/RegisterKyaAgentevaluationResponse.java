// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class RegisterKyaAgentevaluationResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 评测记录id
    @NameInMap("evaluation_id")
    public String evaluationId;

    // 评测接入配置信息
    @NameInMap("access_config")
    public String accessConfig;

    public static RegisterKyaAgentevaluationResponse build(java.util.Map<String, ?> map) throws Exception {
        RegisterKyaAgentevaluationResponse self = new RegisterKyaAgentevaluationResponse();
        return TeaModel.build(map, self);
    }

    public RegisterKyaAgentevaluationResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public RegisterKyaAgentevaluationResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public RegisterKyaAgentevaluationResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public RegisterKyaAgentevaluationResponse setEvaluationId(String evaluationId) {
        this.evaluationId = evaluationId;
        return this;
    }
    public String getEvaluationId() {
        return this.evaluationId;
    }

    public RegisterKyaAgentevaluationResponse setAccessConfig(String accessConfig) {
        this.accessConfig = accessConfig;
        return this;
    }
    public String getAccessConfig() {
        return this.accessConfig;
    }

}
