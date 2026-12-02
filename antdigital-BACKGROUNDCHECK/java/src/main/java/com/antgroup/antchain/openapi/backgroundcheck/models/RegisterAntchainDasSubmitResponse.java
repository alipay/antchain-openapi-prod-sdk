// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.backgroundcheck.models;

import com.aliyun.tea.*;

public class RegisterAntchainDasSubmitResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 被调id
    @NameInMap("check_id")
    public String checkId;

    public static RegisterAntchainDasSubmitResponse build(java.util.Map<String, ?> map) throws Exception {
        RegisterAntchainDasSubmitResponse self = new RegisterAntchainDasSubmitResponse();
        return TeaModel.build(map, self);
    }

    public RegisterAntchainDasSubmitResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public RegisterAntchainDasSubmitResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public RegisterAntchainDasSubmitResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public RegisterAntchainDasSubmitResponse setCheckId(String checkId) {
        this.checkId = checkId;
        return this;
    }
    public String getCheckId() {
        return this.checkId;
    }

}
