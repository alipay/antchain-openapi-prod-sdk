// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.medisaas.models;

import com.aliyun.tea.*;

public class QueryAntdigitalIntellidoctorHealthTicketResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 回调url
    @NameInMap("callback_url")
    public String callbackUrl;

    public static QueryAntdigitalIntellidoctorHealthTicketResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntdigitalIntellidoctorHealthTicketResponse self = new QueryAntdigitalIntellidoctorHealthTicketResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntdigitalIntellidoctorHealthTicketResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntdigitalIntellidoctorHealthTicketResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntdigitalIntellidoctorHealthTicketResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntdigitalIntellidoctorHealthTicketResponse setCallbackUrl(String callbackUrl) {
        this.callbackUrl = callbackUrl;
        return this;
    }
    public String getCallbackUrl() {
        return this.callbackUrl;
    }

}
