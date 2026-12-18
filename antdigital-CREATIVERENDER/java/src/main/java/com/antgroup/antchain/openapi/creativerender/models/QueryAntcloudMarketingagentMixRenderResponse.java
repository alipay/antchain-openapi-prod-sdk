// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentMixRenderResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 渲染任务 ID
    @NameInMap("task_id")
    public String taskId;

    // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
    @NameInMap("status")
    public String status;

    // 成功生成的成片列表，按脚本序号升序返回
    @NameInMap("outputs")
    public java.util.List<VideoOutput> outputs;

    // 未生成成片的脚本列表
    @NameInMap("failed_scripts")
    public java.util.List<FailedScript> failedScripts;

    // 成功生成视频条数
    @NameInMap("generated_count")
    public Long generatedCount;

    // 仅本次渲染阶段费用，整数；向上取整，未知时不返回
    @NameInMap("current_credit")
    public Long currentCredit;

    // FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
    @NameInMap("error_message")
    public String errorMessage;

    public static QueryAntcloudMarketingagentMixRenderResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentMixRenderResponse self = new QueryAntcloudMarketingagentMixRenderResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentMixRenderResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setOutputs(java.util.List<VideoOutput> outputs) {
        this.outputs = outputs;
        return this;
    }
    public java.util.List<VideoOutput> getOutputs() {
        return this.outputs;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setFailedScripts(java.util.List<FailedScript> failedScripts) {
        this.failedScripts = failedScripts;
        return this;
    }
    public java.util.List<FailedScript> getFailedScripts() {
        return this.failedScripts;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setGeneratedCount(Long generatedCount) {
        this.generatedCount = generatedCount;
        return this;
    }
    public Long getGeneratedCount() {
        return this.generatedCount;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setCurrentCredit(Long currentCredit) {
        this.currentCredit = currentCredit;
        return this;
    }
    public Long getCurrentCredit() {
        return this.currentCredit;
    }

    public QueryAntcloudMarketingagentMixRenderResponse setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

}
