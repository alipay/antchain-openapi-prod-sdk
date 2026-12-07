// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.resolveservice.models;

import com.aliyun.tea.*;

public class QueryCustomerOutcallResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // S:成功,F:失败
    @NameInMap("flag")
    public String flag;

    // 0:成功,1:失败
    @NameInMap("code")
    public Long code;

    // 成功or失败
    @NameInMap("msg")
    public String msg;

    // true : 逾期 false: 不逾期
    @NameInMap("data")
    public Boolean data;

    // 是否可拨打
    @NameInMap("can_call")
    public Boolean canCall;

    // 不可拨打原因枚举(canCall=true 时为空/OK),枚举结果码参考外部结果码展示信息
    @NameInMap("reason")
    public String reason;

    public static QueryCustomerOutcallResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryCustomerOutcallResponse self = new QueryCustomerOutcallResponse();
        return TeaModel.build(map, self);
    }

    public QueryCustomerOutcallResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryCustomerOutcallResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryCustomerOutcallResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryCustomerOutcallResponse setFlag(String flag) {
        this.flag = flag;
        return this;
    }
    public String getFlag() {
        return this.flag;
    }

    public QueryCustomerOutcallResponse setCode(Long code) {
        this.code = code;
        return this;
    }
    public Long getCode() {
        return this.code;
    }

    public QueryCustomerOutcallResponse setMsg(String msg) {
        this.msg = msg;
        return this;
    }
    public String getMsg() {
        return this.msg;
    }

    public QueryCustomerOutcallResponse setData(Boolean data) {
        this.data = data;
        return this;
    }
    public Boolean getData() {
        return this.data;
    }

    public QueryCustomerOutcallResponse setCanCall(Boolean canCall) {
        this.canCall = canCall;
        return this;
    }
    public Boolean getCanCall() {
        return this.canCall;
    }

    public QueryCustomerOutcallResponse setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
