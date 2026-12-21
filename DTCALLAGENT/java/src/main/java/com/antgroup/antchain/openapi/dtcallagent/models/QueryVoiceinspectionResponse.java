// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.dtcallagent.models;

import com.aliyun.tea.*;

public class QueryVoiceinspectionResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // qc_record_id
    @NameInMap("qc_record_id")
    public String qcRecordId;

    // 异步任务状态，如 PROCESSING、COMPLETED、FAILED
    @NameInMap("status")
    public String status;

    // 100 分制总分
    @NameInMap("total_score")
    public Long totalScore;

    // result
    @NameInMap("result")
    public String result;

    // 质检规则命中明细
    @NameInMap("checklist")
    public java.util.List<String> checklist;

    public static QueryVoiceinspectionResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryVoiceinspectionResponse self = new QueryVoiceinspectionResponse();
        return TeaModel.build(map, self);
    }

    public QueryVoiceinspectionResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryVoiceinspectionResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryVoiceinspectionResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryVoiceinspectionResponse setQcRecordId(String qcRecordId) {
        this.qcRecordId = qcRecordId;
        return this;
    }
    public String getQcRecordId() {
        return this.qcRecordId;
    }

    public QueryVoiceinspectionResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public QueryVoiceinspectionResponse setTotalScore(Long totalScore) {
        this.totalScore = totalScore;
        return this;
    }
    public Long getTotalScore() {
        return this.totalScore;
    }

    public QueryVoiceinspectionResponse setResult(String result) {
        this.result = result;
        return this;
    }
    public String getResult() {
        return this.result;
    }

    public QueryVoiceinspectionResponse setChecklist(java.util.List<String> checklist) {
        this.checklist = checklist;
        return this;
    }
    public java.util.List<String> getChecklist() {
        return this.checklist;
    }

}
