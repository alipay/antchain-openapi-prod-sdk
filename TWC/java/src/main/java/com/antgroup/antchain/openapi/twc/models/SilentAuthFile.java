// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class SilentAuthFile extends TeaModel {
    // 所属账号id，即个人账号id或机构账号id。如不传，则默认属于对接平台
    /**
     * <strong>example:</strong>
     * <p>1780544516612</p>
     */
    @NameInMap("account_id")
    @Validation(required = true)
    public String accountId;

    // 先计算文件md5值，在对该md5值进行base64编码
    /**
     * <strong>example:</strong>
     * <p>eGMHwA4TWnbg6PYKMxreUQ==</p>
     */
    @NameInMap("content_md5")
    @Validation(required = true)
    public String contentMd5;

    // 目标文件的MIME类型
    /**
     * <strong>example:</strong>
     * <p>application/octet-stream</p>
     */
    @NameInMap("content_type")
    @Validation(required = true)
    public String contentType;

    // 是否需要转成pdf，如果模板文件为.doc/.docx 传true，为pdf传false
    /**
     * <strong>example:</strong>
     * <p>false</p>
     */
    @NameInMap("convert_2_pdf")
    @Validation(required = true)
    public Boolean convert2Pdf;

    // 文件大小，单位byte
    /**
     * <strong>example:</strong>
     * <p>2542635</p>
     */
    @NameInMap("file_size")
    @Validation(required = true)
    public Long fileSize;

    // 文件名称（必须带上文件扩展名，不然会导致后续发起流程校验过不去 示例：合同.pdf ）
    /**
     * <strong>example:</strong>
     * <p>附件.pdf</p>
     */
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    public static SilentAuthFile build(java.util.Map<String, ?> map) throws Exception {
        SilentAuthFile self = new SilentAuthFile();
        return TeaModel.build(map, self);
    }

    public SilentAuthFile setAccountId(String accountId) {
        this.accountId = accountId;
        return this;
    }
    public String getAccountId() {
        return this.accountId;
    }

    public SilentAuthFile setContentMd5(String contentMd5) {
        this.contentMd5 = contentMd5;
        return this;
    }
    public String getContentMd5() {
        return this.contentMd5;
    }

    public SilentAuthFile setContentType(String contentType) {
        this.contentType = contentType;
        return this;
    }
    public String getContentType() {
        return this.contentType;
    }

    public SilentAuthFile setConvert2Pdf(Boolean convert2Pdf) {
        this.convert2Pdf = convert2Pdf;
        return this;
    }
    public Boolean getConvert2Pdf() {
        return this.convert2Pdf;
    }

    public SilentAuthFile setFileSize(Long fileSize) {
        this.fileSize = fileSize;
        return this;
    }
    public Long getFileSize() {
        return this.fileSize;
    }

    public SilentAuthFile setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

}
