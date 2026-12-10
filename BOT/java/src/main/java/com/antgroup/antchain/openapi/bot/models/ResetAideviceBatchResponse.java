// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ResetAideviceBatchResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 设备重置结果
    @NameInMap("device_batch_reset_result")
    public java.util.List<AiDeviceResetResult> deviceBatchResetResult;

    // 成功的设备id
    @NameInMap("success_device_list")
    public java.util.List<String> successDeviceList;

    // 失败的设备集合
    @NameInMap("fail_device_list")
    public java.util.List<String> failDeviceList;

    public static ResetAideviceBatchResponse build(java.util.Map<String, ?> map) throws Exception {
        ResetAideviceBatchResponse self = new ResetAideviceBatchResponse();
        return TeaModel.build(map, self);
    }

    public ResetAideviceBatchResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ResetAideviceBatchResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ResetAideviceBatchResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ResetAideviceBatchResponse setDeviceBatchResetResult(java.util.List<AiDeviceResetResult> deviceBatchResetResult) {
        this.deviceBatchResetResult = deviceBatchResetResult;
        return this;
    }
    public java.util.List<AiDeviceResetResult> getDeviceBatchResetResult() {
        return this.deviceBatchResetResult;
    }

    public ResetAideviceBatchResponse setSuccessDeviceList(java.util.List<String> successDeviceList) {
        this.successDeviceList = successDeviceList;
        return this;
    }
    public java.util.List<String> getSuccessDeviceList() {
        return this.successDeviceList;
    }

    public ResetAideviceBatchResponse setFailDeviceList(java.util.List<String> failDeviceList) {
        this.failDeviceList = failDeviceList;
        return this;
    }
    public java.util.List<String> getFailDeviceList() {
        return this.failDeviceList;
    }

}
