// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.friskdescion.models;

import com.aliyun.tea.*;

public class CreateAntdigitalCorlabModelbackTaskResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 任务唯一标识
    @NameInMap("biz_code")
    public String bizCode;

    // 任务状态：SUCCESS/RUNNING/FAIL
    @NameInMap("status")
    public String status;

    public static CreateAntdigitalCorlabModelbackTaskResponse build(java.util.Map<String, ?> map) throws Exception {
        CreateAntdigitalCorlabModelbackTaskResponse self = new CreateAntdigitalCorlabModelbackTaskResponse();
        return TeaModel.build(map, self);
    }

    public CreateAntdigitalCorlabModelbackTaskResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CreateAntdigitalCorlabModelbackTaskResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CreateAntdigitalCorlabModelbackTaskResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CreateAntdigitalCorlabModelbackTaskResponse setBizCode(String bizCode) {
        this.bizCode = bizCode;
        return this;
    }
    public String getBizCode() {
        return this.bizCode;
    }

    public CreateAntdigitalCorlabModelbackTaskResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
