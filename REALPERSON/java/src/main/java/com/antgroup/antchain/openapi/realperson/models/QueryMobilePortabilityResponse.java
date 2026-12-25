// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.realperson.models;

import com.aliyun.tea.*;

public class QueryMobilePortabilityResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 运营商类型
    @NameInMap("new_operator")
    public String newOperator;

    // 是否携号转网
    @NameInMap("is_number_portability")
    public String isNumberPortability;

    // 扩展参数
    @NameInMap("extern_info")
    public String externInfo;

    public static QueryMobilePortabilityResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryMobilePortabilityResponse self = new QueryMobilePortabilityResponse();
        return TeaModel.build(map, self);
    }

    public QueryMobilePortabilityResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryMobilePortabilityResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryMobilePortabilityResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryMobilePortabilityResponse setNewOperator(String newOperator) {
        this.newOperator = newOperator;
        return this;
    }
    public String getNewOperator() {
        return this.newOperator;
    }

    public QueryMobilePortabilityResponse setIsNumberPortability(String isNumberPortability) {
        this.isNumberPortability = isNumberPortability;
        return this;
    }
    public String getIsNumberPortability() {
        return this.isNumberPortability;
    }

    public QueryMobilePortabilityResponse setExternInfo(String externInfo) {
        this.externInfo = externInfo;
        return this;
    }
    public String getExternInfo() {
        return this.externInfo;
    }

}
