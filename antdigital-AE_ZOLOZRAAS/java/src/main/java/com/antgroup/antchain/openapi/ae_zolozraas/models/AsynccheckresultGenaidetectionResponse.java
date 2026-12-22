// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ae_zolozraas.models;

import com.aliyun.tea.*;

public class AsynccheckresultGenaidetectionResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    public static AsynccheckresultGenaidetectionResponse build(java.util.Map<String, ?> map) throws Exception {
        AsynccheckresultGenaidetectionResponse self = new AsynccheckresultGenaidetectionResponse();
        return TeaModel.build(map, self);
    }

    public AsynccheckresultGenaidetectionResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public AsynccheckresultGenaidetectionResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public AsynccheckresultGenaidetectionResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

}
