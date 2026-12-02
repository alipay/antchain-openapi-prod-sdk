// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class VerifyKyaIdentityResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // verification_id
    @NameInMap("verification_id")
    public String verificationId;

    // collaboration_id
    @NameInMap("collaboration_id")
    public String collaborationId;

    // verifier_did
    @NameInMap("verifier_did")
    public String verifierDid;

    // subject_did
    @NameInMap("subject_did")
    public String subjectDid;

    // requirement_version
    @NameInMap("requirement_version")
    public String requirementVersion;

    // result
    @NameInMap("result")
    public String result;

    // reason_code
    @NameInMap("reason_code")
    public String reasonCode;

    // reason
    @NameInMap("reason")
    public String reason;

    // checked_at
    @NameInMap("checked_at")
    @Validation(pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String checkedAt;

    // valid_until
    @NameInMap("valid_until")
    @Validation(pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String validUntil;

    // 实际核验层级
    @NameInMap("required_layers")
    public java.util.List<String> requiredLayers;

    // 逐层核验结果
    @NameInMap("layer_results")
    public java.util.List<VerificationLayerResult> layerResults;

    public static VerifyKyaIdentityResponse build(java.util.Map<String, ?> map) throws Exception {
        VerifyKyaIdentityResponse self = new VerifyKyaIdentityResponse();
        return TeaModel.build(map, self);
    }

    public VerifyKyaIdentityResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public VerifyKyaIdentityResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public VerifyKyaIdentityResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public VerifyKyaIdentityResponse setVerificationId(String verificationId) {
        this.verificationId = verificationId;
        return this;
    }
    public String getVerificationId() {
        return this.verificationId;
    }

    public VerifyKyaIdentityResponse setCollaborationId(String collaborationId) {
        this.collaborationId = collaborationId;
        return this;
    }
    public String getCollaborationId() {
        return this.collaborationId;
    }

    public VerifyKyaIdentityResponse setVerifierDid(String verifierDid) {
        this.verifierDid = verifierDid;
        return this;
    }
    public String getVerifierDid() {
        return this.verifierDid;
    }

    public VerifyKyaIdentityResponse setSubjectDid(String subjectDid) {
        this.subjectDid = subjectDid;
        return this;
    }
    public String getSubjectDid() {
        return this.subjectDid;
    }

    public VerifyKyaIdentityResponse setRequirementVersion(String requirementVersion) {
        this.requirementVersion = requirementVersion;
        return this;
    }
    public String getRequirementVersion() {
        return this.requirementVersion;
    }

    public VerifyKyaIdentityResponse setResult(String result) {
        this.result = result;
        return this;
    }
    public String getResult() {
        return this.result;
    }

    public VerifyKyaIdentityResponse setReasonCode(String reasonCode) {
        this.reasonCode = reasonCode;
        return this;
    }
    public String getReasonCode() {
        return this.reasonCode;
    }

    public VerifyKyaIdentityResponse setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

    public VerifyKyaIdentityResponse setCheckedAt(String checkedAt) {
        this.checkedAt = checkedAt;
        return this;
    }
    public String getCheckedAt() {
        return this.checkedAt;
    }

    public VerifyKyaIdentityResponse setValidUntil(String validUntil) {
        this.validUntil = validUntil;
        return this;
    }
    public String getValidUntil() {
        return this.validUntil;
    }

    public VerifyKyaIdentityResponse setRequiredLayers(java.util.List<String> requiredLayers) {
        this.requiredLayers = requiredLayers;
        return this;
    }
    public java.util.List<String> getRequiredLayers() {
        return this.requiredLayers;
    }

    public VerifyKyaIdentityResponse setLayerResults(java.util.List<VerificationLayerResult> layerResults) {
        this.layerResults = layerResults;
        return this;
    }
    public java.util.List<VerificationLayerResult> getLayerResults() {
        return this.layerResults;
    }

}
