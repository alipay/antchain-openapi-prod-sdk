// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class InitAntcloudMarketingagentCreativeChunkRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 文件名
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    // 文件总字节数
    @NameInMap("total_bytes")
    @Validation(required = true)
    public Long totalBytes;

    // 调用方幂等请求ID
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    public static InitAntcloudMarketingagentCreativeChunkRequest build(java.util.Map<String, ?> map) throws Exception {
        InitAntcloudMarketingagentCreativeChunkRequest self = new InitAntcloudMarketingagentCreativeChunkRequest();
        return TeaModel.build(map, self);
    }

    public InitAntcloudMarketingagentCreativeChunkRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public InitAntcloudMarketingagentCreativeChunkRequest setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

    public InitAntcloudMarketingagentCreativeChunkRequest setTotalBytes(Long totalBytes) {
        this.totalBytes = totalBytes;
        return this;
    }
    public Long getTotalBytes() {
        return this.totalBytes;
    }

    public InitAntcloudMarketingagentCreativeChunkRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

}
