// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class InitAntcloudMarketingagentCreativeChunkResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 已上传分片序号列表（从0开始）
    @NameInMap("uploaded_indices")
    public java.util.List<Long> uploadedIndices;

    // 分片上传会话ID
    @NameInMap("upload_id")
    public String uploadId;

    // 每片字节数（默认8MiB）
    @NameInMap("chunk_size")
    public Long chunkSize;

    // 总分片数
    @NameInMap("total_chunks")
    public Long totalChunks;

    // 会话状态：ACTIVE/COMPLETED/EXPIRED
    @NameInMap("status")
    public String status;

    public static InitAntcloudMarketingagentCreativeChunkResponse build(java.util.Map<String, ?> map) throws Exception {
        InitAntcloudMarketingagentCreativeChunkResponse self = new InitAntcloudMarketingagentCreativeChunkResponse();
        return TeaModel.build(map, self);
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setUploadedIndices(java.util.List<Long> uploadedIndices) {
        this.uploadedIndices = uploadedIndices;
        return this;
    }
    public java.util.List<Long> getUploadedIndices() {
        return this.uploadedIndices;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setUploadId(String uploadId) {
        this.uploadId = uploadId;
        return this;
    }
    public String getUploadId() {
        return this.uploadId;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setChunkSize(Long chunkSize) {
        this.chunkSize = chunkSize;
        return this;
    }
    public Long getChunkSize() {
        return this.chunkSize;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setTotalChunks(Long totalChunks) {
        this.totalChunks = totalChunks;
        return this;
    }
    public Long getTotalChunks() {
        return this.totalChunks;
    }

    public InitAntcloudMarketingagentCreativeChunkResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
