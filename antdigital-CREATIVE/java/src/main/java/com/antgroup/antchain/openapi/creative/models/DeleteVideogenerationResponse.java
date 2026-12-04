// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creative.models;

import com.aliyun.tea.*;

public class DeleteVideogenerationResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 供应商任务id
    @NameInMap("provider_task_id")
    public String providerTaskId;

    // 已取消
    @NameInMap("cancel_status")
    public String cancelStatus;

    // 错误编码
    @NameInMap("error_code")
    public String errorCode;

    // 错误消息
    @NameInMap("error_message")
    public String errorMessage;

    public static DeleteVideogenerationResponse build(java.util.Map<String, ?> map) throws Exception {
        DeleteVideogenerationResponse self = new DeleteVideogenerationResponse();
        return TeaModel.build(map, self);
    }

    public DeleteVideogenerationResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public DeleteVideogenerationResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public DeleteVideogenerationResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public DeleteVideogenerationResponse setProviderTaskId(String providerTaskId) {
        this.providerTaskId = providerTaskId;
        return this;
    }
    public String getProviderTaskId() {
        return this.providerTaskId;
    }

    public DeleteVideogenerationResponse setCancelStatus(String cancelStatus) {
        this.cancelStatus = cancelStatus;
        return this;
    }
    public String getCancelStatus() {
        return this.cancelStatus;
    }

    public DeleteVideogenerationResponse setErrorCode(String errorCode) {
        this.errorCode = errorCode;
        return this;
    }
    public String getErrorCode() {
        return this.errorCode;
    }

    public DeleteVideogenerationResponse setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

}
