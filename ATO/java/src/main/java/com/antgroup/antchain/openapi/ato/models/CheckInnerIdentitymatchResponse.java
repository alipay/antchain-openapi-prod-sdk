// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class CheckInnerIdentitymatchResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 校验结果：PASSED/FAILED/SKIPPED
    @NameInMap("result")
    @Validation(required = true)
    public String result;

    // 失败码，仅FAILED时有值
    @NameInMap("reason")
    public String reason;

    public static CheckInnerIdentitymatchResponse build(java.util.Map<String, ?> map) throws Exception {
        CheckInnerIdentitymatchResponse self = new CheckInnerIdentitymatchResponse();
        return TeaModel.build(map, self);
    }

    public CheckInnerIdentitymatchResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CheckInnerIdentitymatchResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CheckInnerIdentitymatchResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CheckInnerIdentitymatchResponse setResult(String result) {
        this.result = result;
        return this;
    }
    public String getResult() {
        return this.result;
    }

    public CheckInnerIdentitymatchResponse setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
