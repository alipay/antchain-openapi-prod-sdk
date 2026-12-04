// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    @NameInMap("kb_id")
    @Validation(required = true)
    public String kbId;

    // 已有ai_knowledge_document.doc_id
    @NameInMap("doc_id")
    @Validation(required = true)
    public String docId;

    // 已有解析任务关联，接纳时可能尚未分配
    @NameInMap("parse_task_id")
    @Validation(required = true)
    public String parseTaskId;

    // 枚举:PENDING,PROCESSING,COMPLETED,FAILED
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 现有文档error_message，脱敏返回
    @NameInMap("error_message")
    @Validation(required = true)
    public String errorMessage;

    // 文件名
    @NameInMap("file_name")
    @Validation(required = true)
    public String fileName;

    // 文件类型
    @NameInMap("file_type")
    public String fileType;

    // 文件大小（字节）
    @NameInMap("file_size")
    public String fileSize;

    // 解析开始时间（ISO 8601 带时区；未开始为 null）
    @NameInMap("parse_start_time")
    public String parseStartTime;

    // 创建时间（ISO 8601 带时区）
    @NameInMap("created_at")
    @Validation(required = true)
    public String createdAt;

    public static StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse build(java.util.Map<String, ?> map) throws Exception {
        StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse self = new StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse();
        return TeaModel.build(map, self);
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setKbId(String kbId) {
        this.kbId = kbId;
        return this;
    }
    public String getKbId() {
        return this.kbId;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setDocId(String docId) {
        this.docId = docId;
        return this;
    }
    public String getDocId() {
        return this.docId;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setParseTaskId(String parseTaskId) {
        this.parseTaskId = parseTaskId;
        return this;
    }
    public String getParseTaskId() {
        return this.parseTaskId;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setErrorMessage(String errorMessage) {
        this.errorMessage = errorMessage;
        return this;
    }
    public String getErrorMessage() {
        return this.errorMessage;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setFileName(String fileName) {
        this.fileName = fileName;
        return this;
    }
    public String getFileName() {
        return this.fileName;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setFileType(String fileType) {
        this.fileType = fileType;
        return this;
    }
    public String getFileType() {
        return this.fileType;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setFileSize(String fileSize) {
        this.fileSize = fileSize;
        return this;
    }
    public String getFileSize() {
        return this.fileSize;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setParseStartTime(String parseStartTime) {
        this.parseStartTime = parseStartTime;
        return this;
    }
    public String getParseStartTime() {
        return this.parseStartTime;
    }

    public StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse setCreatedAt(String createdAt) {
        this.createdAt = createdAt;
        return this;
    }
    public String getCreatedAt() {
        return this.createdAt;
    }

}
