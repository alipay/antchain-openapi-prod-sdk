// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiKbDocumentInfo extends TeaModel {
    // 文档ID（K07 状态查询/K08 删除的入参）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("doc_id")
    @Validation(required = true)
    public String docId;

    // 文件名
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    // 文件类型（TXT/MD/JSON/CSV/XLSX/XLS/DOCX/DOC/PDF）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("file_type")
    public String fileType;

    // 文件大小（字节）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("file_size")
    public String fileSize;

    // 解析状态：PENDING/PROCESSING/COMPLETED/FAILED
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 解析失败原因（脱敏；仅 FAILED 时有值）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("error_message")
    public String errorMessage;

    // 解析任务ID（可能尚未分配）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("parse_task_id")
    public String parseTaskId;

    // 创建时间（ISO 8601 带时区）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("created_at")
    @Validation(required = true)
    public String createdAt;

    public static OpenApiKbDocumentInfo build(java.util.Map<String, ?> map) throws Exception {
        OpenApiKbDocumentInfo self = new OpenApiKbDocumentInfo();
        return TeaModel.build(map, self);
    }

    public OpenApiKbDocumentInfo setDocId(String docId) {
        this.docId = docId;
        return this;
    }
    public String getDocId() {
        return this.docId;
    }

    public OpenApiKbDocumentInfo setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

    public OpenApiKbDocumentInfo setFileType(String fileType) {
        this.fileType = fileType;
        return this;
    }
    public String getFileType() {
        return this.fileType;
    }

    public OpenApiKbDocumentInfo setFileSize(String fileSize) {
        this.fileSize = fileSize;
        return this;
    }
    public String getFileSize() {
        return this.fileSize;
    }

    public OpenApiKbDocumentInfo setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public OpenApiKbDocumentInfo setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

    public OpenApiKbDocumentInfo setParseTaskId(String parseTaskId) {
        this.parseTaskId = parseTaskId;
        return this;
    }
    public String getParseTaskId() {
        return this.parseTaskId;
    }

    public OpenApiKbDocumentInfo setCreatedAt(String createdAt) {
        this.createdAt = createdAt;
        return this;
    }
    public String getCreatedAt() {
        return this.createdAt;
    }

}
