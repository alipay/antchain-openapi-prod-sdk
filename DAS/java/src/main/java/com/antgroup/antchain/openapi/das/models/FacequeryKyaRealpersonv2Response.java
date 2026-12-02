// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class FacequeryKyaRealpersonv2Response extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 刷脸认证单编号
    @NameInMap("certify_id")
    @Validation(required = true)
    public String certifyId;

    // 认证状态，PENDING、PASSED、FAILED 或 EXPIRED
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 通过或失败终态的认证结论
    @NameInMap("passed")
    public Boolean passed;

    // 可选的失败原因
    @NameInMap("reason")
    public String reason;

    public static FacequeryKyaRealpersonv2Response build(java.util.Map<String, ?> map) throws Exception {
        FacequeryKyaRealpersonv2Response self = new FacequeryKyaRealpersonv2Response();
        return TeaModel.build(map, self);
    }

    public FacequeryKyaRealpersonv2Response setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public FacequeryKyaRealpersonv2Response setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public FacequeryKyaRealpersonv2Response setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public FacequeryKyaRealpersonv2Response setCertifyId(String certifyId) {
        this.certifyId = certifyId;
        return this;
    }
    public String getCertifyId() {
        return this.certifyId;
    }

    public FacequeryKyaRealpersonv2Response setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public FacequeryKyaRealpersonv2Response setPassed(Boolean passed) {
        this.passed = passed;
        return this;
    }
    public Boolean getPassed() {
        return this.passed;
    }

    public FacequeryKyaRealpersonv2Response setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
