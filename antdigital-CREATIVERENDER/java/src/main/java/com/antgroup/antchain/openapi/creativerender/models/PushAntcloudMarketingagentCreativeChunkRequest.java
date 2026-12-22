// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class PushAntcloudMarketingagentCreativeChunkRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // string
    /**
     * <p>待上传文件</p>
     */
    @NameInMap("fileObject")
    public java.io.InputStream fileObject;

    /**
     * <p>待上传文件名</p>
     */
    @NameInMap("fileObjectName")
    public String fileObjectName;

    @NameInMap("file_id")
    @Validation(required = true)
    public String fileId;

    // 分片上传会话ID
    @NameInMap("upload_id")
    @Validation(required = true)
    public String uploadId;

    // 分片序号（从0开始）
    @NameInMap("index")
    @Validation(required = true)
    public Long index;

    public static PushAntcloudMarketingagentCreativeChunkRequest build(java.util.Map<String, ?> map) throws Exception {
        PushAntcloudMarketingagentCreativeChunkRequest self = new PushAntcloudMarketingagentCreativeChunkRequest();
        return TeaModel.build(map, self);
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setUploadId(String uploadId) {
        this.uploadId = uploadId;
        return this;
    }
    public String getUploadId() {
        return this.uploadId;
    }

    public PushAntcloudMarketingagentCreativeChunkRequest setIndex(Long index) {
        this.index = index;
        return this;
    }
    public Long getIndex() {
        return this.index;
    }

}
