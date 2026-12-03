// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class RecordquerySilentauthAuthResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 组织机构名称
    @NameInMap("merchant_id")
    public String merchantId;

    // 组织机构证件类型（CRED_ORG_USCC统一社会信用代码/CRED_ORG_REGCODE工商注册号）
    @NameInMap("merchant_name")
    public String merchantName;

    // 授权生效时间（unix毫秒时间戳，对齐e签宝官方出参）
    @NameInMap("start_time")
    public Long startTime;

    // 授权失效时间（unix毫秒时间戳，对齐e签宝官方出参）
    @NameInMap("end_time")
    public Long endTime;

    public static RecordquerySilentauthAuthResponse build(java.util.Map<String, ?> map) throws Exception {
        RecordquerySilentauthAuthResponse self = new RecordquerySilentauthAuthResponse();
        return TeaModel.build(map, self);
    }

    public RecordquerySilentauthAuthResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public RecordquerySilentauthAuthResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public RecordquerySilentauthAuthResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public RecordquerySilentauthAuthResponse setMerchantId(String merchantId) {
        this.merchantId = merchantId;
        return this;
    }
    public String getMerchantId() {
        return this.merchantId;
    }

    public RecordquerySilentauthAuthResponse setMerchantName(String merchantName) {
        this.merchantName = merchantName;
        return this;
    }
    public String getMerchantName() {
        return this.merchantName;
    }

    public RecordquerySilentauthAuthResponse setStartTime(Long startTime) {
        this.startTime = startTime;
        return this;
    }
    public Long getStartTime() {
        return this.startTime;
    }

    public RecordquerySilentauthAuthResponse setEndTime(Long endTime) {
        this.endTime = endTime;
        return this;
    }
    public Long getEndTime() {
        return this.endTime;
    }

}
