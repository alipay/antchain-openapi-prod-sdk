// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class PushAntcloudMarketingagentCreativeChunkResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 已接收分片数
    @NameInMap("received_chunks")
    public Long receivedChunks;

    // 总分片数
    @NameInMap("total_chunks")
    public Long totalChunks;

    public static PushAntcloudMarketingagentCreativeChunkResponse build(java.util.Map<String, ?> map) throws Exception {
        PushAntcloudMarketingagentCreativeChunkResponse self = new PushAntcloudMarketingagentCreativeChunkResponse();
        return TeaModel.build(map, self);
    }

    public PushAntcloudMarketingagentCreativeChunkResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public PushAntcloudMarketingagentCreativeChunkResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public PushAntcloudMarketingagentCreativeChunkResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public PushAntcloudMarketingagentCreativeChunkResponse setReceivedChunks(Long receivedChunks) {
        this.receivedChunks = receivedChunks;
        return this;
    }
    public Long getReceivedChunks() {
        return this.receivedChunks;
    }

    public PushAntcloudMarketingagentCreativeChunkResponse setTotalChunks(Long totalChunks) {
        this.totalChunks = totalChunks;
        return this;
    }
    public Long getTotalChunks() {
        return this.totalChunks;
    }

}
