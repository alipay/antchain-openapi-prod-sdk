// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentMixScriptResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 脚本任务 ID
    @NameInMap("task_id")
    public String taskId;

    // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
    @NameInMap("status")
    public String status;

    // 脚本版本；首次为 1，每次重生成加 1
    @NameInMap("script_version")
    public Long scriptVersion;

    // 本次任务生成脚本条数
    @NameInMap("video_count")
    public Long videoCount;

    // 素材解析汇总
    @NameInMap("media_report")
    public MediaReport mediaReport;

    // 混剪脚本列表
    @NameInMap("scripts")
    public java.util.List<MixScript> scripts;

    // 复刻场景的参考视频拆解详情；THEME 为空或不返回
    @NameInMap("analysis_detail")
    public String analysisDetail;

    // 复刻场景的原片逐镜拆解；THEME 为空或不返回
    @NameInMap("original_storyboards")
    public String originalStoryboards;

    // 本次脚本阶段费用，整数；向上取整，未知时不返回
    @NameInMap("current_credit")
    public Long currentCredit;

    // FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
    @NameInMap("error_message")
    public String errorMessage;

    public static QueryAntcloudMarketingagentMixScriptResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentMixScriptResponse self = new QueryAntcloudMarketingagentMixScriptResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentMixScriptResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setScriptVersion(Long scriptVersion) {
        this.scriptVersion = scriptVersion;
        return this;
    }
    public Long getScriptVersion() {
        return this.scriptVersion;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setVideoCount(Long videoCount) {
        this.videoCount = videoCount;
        return this;
    }
    public Long getVideoCount() {
        return this.videoCount;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setMediaReport(MediaReport mediaReport) {
        this.mediaReport = mediaReport;
        return this;
    }
    public MediaReport getMediaReport() {
        return this.mediaReport;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setScripts(java.util.List<MixScript> scripts) {
        this.scripts = scripts;
        return this;
    }
    public java.util.List<MixScript> getScripts() {
        return this.scripts;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setAnalysisDetail(String analysisDetail) {
        this.analysisDetail = analysisDetail;
        return this;
    }
    public String getAnalysisDetail() {
        return this.analysisDetail;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setOriginalStoryboards(String originalStoryboards) {
        this.originalStoryboards = originalStoryboards;
        return this;
    }
    public String getOriginalStoryboards() {
        return this.originalStoryboards;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setCurrentCredit(Long currentCredit) {
        this.currentCredit = currentCredit;
        return this;
    }
    public Long getCurrentCredit() {
        return this.currentCredit;
    }

    public QueryAntcloudMarketingagentMixScriptResponse setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

}
