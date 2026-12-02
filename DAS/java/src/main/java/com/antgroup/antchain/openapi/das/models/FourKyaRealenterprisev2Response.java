// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class FourKyaRealenterprisev2Response extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 要素是否匹配
    @NameInMap("matched")
    @Validation(required = true)
    public Boolean matched;

    public static FourKyaRealenterprisev2Response build(java.util.Map<String, ?> map) throws Exception {
        FourKyaRealenterprisev2Response self = new FourKyaRealenterprisev2Response();
        return TeaModel.build(map, self);
    }

    public FourKyaRealenterprisev2Response setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public FourKyaRealenterprisev2Response setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public FourKyaRealenterprisev2Response setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public FourKyaRealenterprisev2Response setMatched(Boolean matched) {
        this.matched = matched;
        return this;
    }
    public Boolean getMatched() {
        return this.matched;
    }

}
