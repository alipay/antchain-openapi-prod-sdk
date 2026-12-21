// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.smartpromotion.models;

import com.aliyun.tea.*;

public class ReportAntchainAtoPromotionSubscriberdataResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 回显入参report_id，便于订阅方对账
    @NameInMap("report_id")
    @Validation(maxLength = 64)
    public String reportId;

    public static ReportAntchainAtoPromotionSubscriberdataResponse build(java.util.Map<String, ?> map) throws Exception {
        ReportAntchainAtoPromotionSubscriberdataResponse self = new ReportAntchainAtoPromotionSubscriberdataResponse();
        return TeaModel.build(map, self);
    }

    public ReportAntchainAtoPromotionSubscriberdataResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ReportAntchainAtoPromotionSubscriberdataResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ReportAntchainAtoPromotionSubscriberdataResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ReportAntchainAtoPromotionSubscriberdataResponse setReportId(String reportId) {
        this.reportId = reportId;
        return this;
    }
    public String getReportId() {
        return this.reportId;
    }

}
