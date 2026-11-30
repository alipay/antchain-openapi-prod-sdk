// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CreateAuthResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 授权流程ID
    @NameInMap("auth_id")
    public String authId;

    // 授权方式
    @NameInMap("authorized_way")
    public String authorizedWay;

    // 签署链接，仅 ONLINE 返回
    @NameInMap("sign_url")
    public String signUrl;

    // 授权资料下载地址，仅 OFFLINE 返回
    @NameInMap("file_url")
    public String fileUrl;

    public static CreateAuthResponse build(java.util.Map<String, ?> map) throws Exception {
        CreateAuthResponse self = new CreateAuthResponse();
        return TeaModel.build(map, self);
    }

    public CreateAuthResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CreateAuthResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CreateAuthResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CreateAuthResponse setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

    public CreateAuthResponse setAuthorizedWay(String authorizedWay) {
        this.authorizedWay = authorizedWay;
        return this;
    }
    public String getAuthorizedWay() {
        return this.authorizedWay;
    }

    public CreateAuthResponse setSignUrl(String signUrl) {
        this.signUrl = signUrl;
        return this;
    }
    public String getSignUrl() {
        return this.signUrl;
    }

    public CreateAuthResponse setFileUrl(String fileUrl) {
        this.fileUrl = fileUrl;
        return this;
    }
    public String getFileUrl() {
        return this.fileUrl;
    }

}
