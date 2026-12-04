// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.riskplus.models;

import com.aliyun.tea.*;

public class NotifyBenefithubRiskWorkerloginResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // PC端工作台跳转链接
    @NameInMap("workbench_url")
    public String workbenchUrl;

    public static NotifyBenefithubRiskWorkerloginResponse build(java.util.Map<String, ?> map) throws Exception {
        NotifyBenefithubRiskWorkerloginResponse self = new NotifyBenefithubRiskWorkerloginResponse();
        return TeaModel.build(map, self);
    }

    public NotifyBenefithubRiskWorkerloginResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public NotifyBenefithubRiskWorkerloginResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public NotifyBenefithubRiskWorkerloginResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public NotifyBenefithubRiskWorkerloginResponse setWorkbenchUrl(String workbenchUrl) {
        this.workbenchUrl = workbenchUrl;
        return this;
    }
    public String getWorkbenchUrl() {
        return this.workbenchUrl;
    }

}
