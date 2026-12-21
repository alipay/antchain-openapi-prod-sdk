// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class UploadIotsuccessExpertImportRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 专家包ZIP文件名
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    // 文件字节数
    @NameInMap("content_length")
    @Validation(required = true)
    public Long contentLength;

    // 文件SHA-256摘要，十六进制小写
    @NameInMap("sha256")
    @Validation(required = true)
    public String sha256;

    public static UploadIotsuccessExpertImportRequest build(java.util.Map<String, ?> map) throws Exception {
        UploadIotsuccessExpertImportRequest self = new UploadIotsuccessExpertImportRequest();
        return TeaModel.build(map, self);
    }

    public UploadIotsuccessExpertImportRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UploadIotsuccessExpertImportRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UploadIotsuccessExpertImportRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public UploadIotsuccessExpertImportRequest setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

    public UploadIotsuccessExpertImportRequest setContentLength(Long contentLength) {
        this.contentLength = contentLength;
        return this;
    }
    public Long getContentLength() {
        return this.contentLength;
    }

    public UploadIotsuccessExpertImportRequest setSha256(String sha256) {
        this.sha256 = sha256;
        return this;
    }
    public String getSha256() {
        return this.sha256;
    }

}
