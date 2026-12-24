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

    // 企业统一社会信用代码
    @NameInMap("merchant_id")
    public String merchantId;

    // 企业名称，须与工商登记一致
    @NameInMap("merchant_name")
    public String merchantName;

    // 授权生效时间（yyyy-mm-dd）
    @NameInMap("start_time")
    public String startTime;

    // 授权失效时间（yyyy-mm-dd）
    @NameInMap("end_time")
    public String endTime;

    // 授权状态：1 进行中、2 授权成功、3 授权失败、4 取消授权
    @NameInMap("status")
    public String status;

    // 授权失败原因，status 为 3 时返回
    @NameInMap("fail_reason")
    public String failReason;

    // 授权资料下载地址
    // 授权类型为OFFLINE且状态=1时
    @NameInMap("file_url")
    public String fileUrl;

    // 授权流程签署链接，链接90天内有效
    // 授权状态为ONLINE且status=1时
    @NameInMap("sign_url")
    public String signUrl;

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

    public RecordquerySilentauthAuthResponse setStartTime(String startTime) {
        this.startTime = startTime;
        return this;
    }
    public String getStartTime() {
        return this.startTime;
    }

    public RecordquerySilentauthAuthResponse setEndTime(String endTime) {
        this.endTime = endTime;
        return this;
    }
    public String getEndTime() {
        return this.endTime;
    }

    public RecordquerySilentauthAuthResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public RecordquerySilentauthAuthResponse setFailReason(String failReason) {
        this.failReason = failReason;
        return this;
    }
    public String getFailReason() {
        return this.failReason;
    }

    public RecordquerySilentauthAuthResponse setFileUrl(String fileUrl) {
        this.fileUrl = fileUrl;
        return this;
    }
    public String getFileUrl() {
        return this.fileUrl;
    }

    public RecordquerySilentauthAuthResponse setSignUrl(String signUrl) {
        this.signUrl = signUrl;
        return this;
    }
    public String getSignUrl() {
        return this.signUrl;
    }

}
