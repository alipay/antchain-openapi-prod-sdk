// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.phonereuse.models;

import com.aliyun.tea.*;

public class QueryDiRealpersonMobileAttributionResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 业务返回信息
    @NameInMap("data")
    public String data;

    // 扩展字段
    @NameInMap("extern_info")
    public String externInfo;

    public static QueryDiRealpersonMobileAttributionResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryDiRealpersonMobileAttributionResponse self = new QueryDiRealpersonMobileAttributionResponse();
        return TeaModel.build(map, self);
    }

    public QueryDiRealpersonMobileAttributionResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryDiRealpersonMobileAttributionResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryDiRealpersonMobileAttributionResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryDiRealpersonMobileAttributionResponse setData(String data) {
        this.data = data;
        return this;
    }
    public String getData() {
        return this.data;
    }

    public QueryDiRealpersonMobileAttributionResponse setExternInfo(String externInfo) {
        this.externInfo = externInfo;
        return this;
    }
    public String getExternInfo() {
        return this.externInfo;
    }

}
