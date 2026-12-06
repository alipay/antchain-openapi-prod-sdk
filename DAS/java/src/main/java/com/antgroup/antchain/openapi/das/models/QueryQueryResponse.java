// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryQueryResponse extends TeaModel {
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

    // 状态
    @NameInMap("status")
    public String status;

    // 被调结果
    @NameInMap("verify_data")
    public String verifyData;

    // 提示
    @NameInMap("message")
    public String message;

    public static QueryQueryResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryQueryResponse self = new QueryQueryResponse();
        return TeaModel.build(map, self);
    }

    public QueryQueryResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryQueryResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryQueryResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryQueryResponse setCheckId(String checkId) {
        this.checkId = checkId;
        return this;
    }
    public String getCheckId() {
        return this.checkId;
    }

    public QueryQueryResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public QueryQueryResponse setVerifyData(String verifyData) {
        this.verifyData = verifyData;
        return this;
    }
    public String getVerifyData() {
        return this.verifyData;
    }

    public QueryQueryResponse setMessage(String message) {
        this.message = message;
        return this;
    }
    public String getMessage() {
        return this.message;
    }

}
