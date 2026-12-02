// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class QueryKyaBindingResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 绑定实体对应的did
    @NameInMap("target_controller_did")
    public String targetControllerDid;

    // 绑定实体对应的名称
    @NameInMap("target_controller_name")
    public String targetControllerName;

    public static QueryKyaBindingResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryKyaBindingResponse self = new QueryKyaBindingResponse();
        return TeaModel.build(map, self);
    }

    public QueryKyaBindingResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryKyaBindingResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryKyaBindingResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryKyaBindingResponse setTargetControllerDid(String targetControllerDid) {
        this.targetControllerDid = targetControllerDid;
        return this;
    }
    public String getTargetControllerDid() {
        return this.targetControllerDid;
    }

    public QueryKyaBindingResponse setTargetControllerName(String targetControllerName) {
        this.targetControllerName = targetControllerName;
        return this;
    }
    public String getTargetControllerName() {
        return this.targetControllerName;
    }

}
