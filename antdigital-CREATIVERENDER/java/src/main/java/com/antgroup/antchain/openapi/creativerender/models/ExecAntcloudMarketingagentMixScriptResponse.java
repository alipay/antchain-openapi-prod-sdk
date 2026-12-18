// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class ExecAntcloudMarketingagentMixScriptResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 脚本任务标识，用于查询脚本和后续重生成、出片；按不透明字符串原样保存
    @NameInMap("task_id")
    public String taskId;

    // 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
    @NameInMap("status")
    public String status;

    public static ExecAntcloudMarketingagentMixScriptResponse build(java.util.Map<String, ?> map) throws Exception {
        ExecAntcloudMarketingagentMixScriptResponse self = new ExecAntcloudMarketingagentMixScriptResponse();
        return TeaModel.build(map, self);
    }

    public ExecAntcloudMarketingagentMixScriptResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ExecAntcloudMarketingagentMixScriptResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ExecAntcloudMarketingagentMixScriptResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ExecAntcloudMarketingagentMixScriptResponse setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public ExecAntcloudMarketingagentMixScriptResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
