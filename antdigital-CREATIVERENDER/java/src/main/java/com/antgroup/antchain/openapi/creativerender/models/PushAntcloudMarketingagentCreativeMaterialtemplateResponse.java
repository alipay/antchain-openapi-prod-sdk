// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class PushAntcloudMarketingagentCreativeMaterialtemplateResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 上传受理后唯一的业务出参。调用 antcloud.marketingagent.creative.materialtemplate.query 查询任务。查询确认处理成功并将模板存为参考素材后，才返回可引用的 material_id。上传时不登记参考素材。
    @NameInMap("task_id")
    public String taskId;

    public static PushAntcloudMarketingagentCreativeMaterialtemplateResponse build(java.util.Map<String, ?> map) throws Exception {
        PushAntcloudMarketingagentCreativeMaterialtemplateResponse self = new PushAntcloudMarketingagentCreativeMaterialtemplateResponse();
        return TeaModel.build(map, self);
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

}
