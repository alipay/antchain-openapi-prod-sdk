// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class QueryAideviceBatchresetResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // []
    @NameInMap("ai_device_batch_reset_result")
    public java.util.List<AiDeviceResetResult> aiDeviceBatchResetResult;

    public static QueryAideviceBatchresetResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAideviceBatchresetResponse self = new QueryAideviceBatchresetResponse();
        return TeaModel.build(map, self);
    }

    public QueryAideviceBatchresetResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAideviceBatchresetResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAideviceBatchresetResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAideviceBatchresetResponse setAiDeviceBatchResetResult(java.util.List<AiDeviceResetResult> aiDeviceBatchResetResult) {
        this.aiDeviceBatchResetResult = aiDeviceBatchResetResult;
        return this;
    }
    public java.util.List<AiDeviceResetResult> getAiDeviceBatchResetResult() {
        return this.aiDeviceBatchResetResult;
    }

}
