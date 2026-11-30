// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class UploadFileRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 文件名称，必须带真实扩展名
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    // 文件大小，单位 byte，不超过 20MB
    @NameInMap("file_size")
    @Validation(required = true)
    public Long fileSize;

    // 文件 MD5 的 base64 编码
    @NameInMap("content_md5")
    @Validation(required = true)
    public String contentMd5;

    // 文件 MIME 类型
    @NameInMap("content_type")
    @Validation(required = true)
    public String contentType;

    // 是否转 PDF，默认 false
    @NameInMap("convert2_pdf")
    public Boolean convert2Pdf;

    // 来源租户ID
    @NameInMap("src_tenant_id")
    public String srcTenantId;

    // 来源商户统一社会信用代码
    @NameInMap("src_merchant_id")
    public String srcMerchantId;

    public static UploadFileRequest build(java.util.Map<String, ?> map) throws Exception {
        UploadFileRequest self = new UploadFileRequest();
        return TeaModel.build(map, self);
    }

    public UploadFileRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UploadFileRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UploadFileRequest setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

    public UploadFileRequest setFileSize(Long fileSize) {
        this.fileSize = fileSize;
        return this;
    }
    public Long getFileSize() {
        return this.fileSize;
    }

    public UploadFileRequest setContentMd5(String contentMd5) {
        this.contentMd5 = contentMd5;
        return this;
    }
    public String getContentMd5() {
        return this.contentMd5;
    }

    public UploadFileRequest setContentType(String contentType) {
        this.contentType = contentType;
        return this;
    }
    public String getContentType() {
        return this.contentType;
    }

    public UploadFileRequest setConvert2Pdf(Boolean convert2Pdf) {
        this.convert2Pdf = convert2Pdf;
        return this;
    }
    public Boolean getConvert2Pdf() {
        return this.convert2Pdf;
    }

    public UploadFileRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public UploadFileRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
