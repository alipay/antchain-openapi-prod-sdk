// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class QuerySilentauthAuthResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 机构账号ID
    @NameInMap("organization_id")
    public String organizationId;

    // 企业名称
    @NameInMap("name")
    public String name;

    // 统一社会信用代码
    @NameInMap("id_number")
    public String idNumber;

    // 授权状态：1 进行中、2 成功、3 失败、4 取消
    @NameInMap("status")
    public Long status;

    // 失败原因，status 为 3 时返回
    @NameInMap("fail_reason")
    public String failReason;

    // 授权生效时间，格式 yyyyMMdd
    @NameInMap("valid_start_time")
    public String validStartTime;

    // 授权失效时间，格式 yyyyMMdd
    @NameInMap("valid_end_time")
    public String validEndTime;

    // 授权书下载链接，60分钟内有效
    @NameInMap("auth_download_url")
    public String authDownloadUrl;

    public static QuerySilentauthAuthResponse build(java.util.Map<String, ?> map) throws Exception {
        QuerySilentauthAuthResponse self = new QuerySilentauthAuthResponse();
        return TeaModel.build(map, self);
    }

    public QuerySilentauthAuthResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QuerySilentauthAuthResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QuerySilentauthAuthResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QuerySilentauthAuthResponse setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public QuerySilentauthAuthResponse setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public QuerySilentauthAuthResponse setIdNumber(String idNumber) {
        this.idNumber = idNumber;
        return this;
    }
    public String getIdNumber() {
        return this.idNumber;
    }

    public QuerySilentauthAuthResponse setStatus(Long status) {
        this.status = status;
        return this;
    }
    public Long getStatus() {
        return this.status;
    }

    public QuerySilentauthAuthResponse setFailReason(String failReason) {
        this.failReason = failReason;
        return this;
    }
    public String getFailReason() {
        return this.failReason;
    }

    public QuerySilentauthAuthResponse setValidStartTime(String validStartTime) {
        this.validStartTime = validStartTime;
        return this;
    }
    public String getValidStartTime() {
        return this.validStartTime;
    }

    public QuerySilentauthAuthResponse setValidEndTime(String validEndTime) {
        this.validEndTime = validEndTime;
        return this;
    }
    public String getValidEndTime() {
        return this.validEndTime;
    }

    public QuerySilentauthAuthResponse setAuthDownloadUrl(String authDownloadUrl) {
        this.authDownloadUrl = authDownloadUrl;
        return this;
    }
    public String getAuthDownloadUrl() {
        return this.authDownloadUrl;
    }

}
