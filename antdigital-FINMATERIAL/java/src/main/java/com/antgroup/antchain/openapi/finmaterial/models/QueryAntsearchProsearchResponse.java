// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.finmaterial.models;

import com.aliyun.tea.*;

public class QueryAntsearchProsearchResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 统一响应元信息
    @NameInMap("response_metadata")
    public ResponseMetadata responseMetadata;

    // 本次的搜索结果
    @NameInMap("result")
    public Result result;

    public static QueryAntsearchProsearchResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntsearchProsearchResponse self = new QueryAntsearchProsearchResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntsearchProsearchResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntsearchProsearchResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntsearchProsearchResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntsearchProsearchResponse setResponseMetadata(ResponseMetadata responseMetadata) {
        this.responseMetadata = responseMetadata;
        return this;
    }
    public ResponseMetadata getResponseMetadata() {
        return this.responseMetadata;
    }

    public QueryAntsearchProsearchResponse setResult(Result result) {
        this.result = result;
        return this;
    }
    public Result getResult() {
        return this.result;
    }

}
