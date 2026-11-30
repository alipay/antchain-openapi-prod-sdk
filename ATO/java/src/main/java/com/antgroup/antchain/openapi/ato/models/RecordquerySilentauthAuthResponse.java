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
    @NameInMap("org_name")
    public String orgName;

    // 组织机构证件类型（CRED_ORG_USCC统一社会信用代码/CRED_ORG_REGCODE工商注册号）
    @NameInMap("org_cert_type")
    public String orgCertType;

    // 组织机构证件号
    @NameInMap("org_cert_no")
    public String orgCertNo;

    // 授权生效时间（unix毫秒时间戳，对齐e签宝官方出参）
    @NameInMap("auth_start_time")
    public Long authStartTime;

    // 授权失效时间（unix毫秒时间戳，对齐e签宝官方出参）
    @NameInMap("auth_end_time")
    public Long authEndTime;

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

    public RecordquerySilentauthAuthResponse setOrgName(String orgName) {
        this.orgName = orgName;
        return this;
    }
    public String getOrgName() {
        return this.orgName;
    }

    public RecordquerySilentauthAuthResponse setOrgCertType(String orgCertType) {
        this.orgCertType = orgCertType;
        return this;
    }
    public String getOrgCertType() {
        return this.orgCertType;
    }

    public RecordquerySilentauthAuthResponse setOrgCertNo(String orgCertNo) {
        this.orgCertNo = orgCertNo;
        return this;
    }
    public String getOrgCertNo() {
        return this.orgCertNo;
    }

    public RecordquerySilentauthAuthResponse setAuthStartTime(Long authStartTime) {
        this.authStartTime = authStartTime;
        return this;
    }
    public Long getAuthStartTime() {
        return this.authStartTime;
    }

    public RecordquerySilentauthAuthResponse setAuthEndTime(Long authEndTime) {
        this.authEndTime = authEndTime;
        return this;
    }
    public Long getAuthEndTime() {
        return this.authEndTime;
    }

}
