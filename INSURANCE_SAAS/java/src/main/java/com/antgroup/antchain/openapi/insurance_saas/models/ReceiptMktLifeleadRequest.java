// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.insurance_saas.models;

import com.aliyun.tea.*;

public class ReceiptMktLifeleadRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 回执请求ID
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 保险营销项目ID
    @NameInMap("project_id")
    @Validation(required = true)
    public String projectId;

    // 线索接收请求时的请求id，用于命中线索批次
    @NameInMap("register_request_id")
    @Validation(required = true)
    public String registerRequestId;

    // 统一线索ID，须与该批次通知时一致
    @NameInMap("lead_id")
    @Validation(required = true)
    public String leadId;

    // 外呼任务ID，蚂蚁据此映射加V链路
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    // 服务商外呼流水号
    @NameInMap("out_serial_no")
    public String outSerialNo;

    // 外呼回执明细的 JSON 字符串
    @NameInMap("message_detail")
    @Validation(required = true)
    public String messageDetail;

    // 扩展字段（JSON 字符串）
    @NameInMap("ext_info")
    public String extInfo;

    // 加密用户标识
    @NameInMap("encrypted_user_id")
    public String encryptedUserId;

    // 加密类型
    @NameInMap("encrypted_type")
    public String encryptedType;

    public static ReceiptMktLifeleadRequest build(java.util.Map<String, ?> map) throws Exception {
        ReceiptMktLifeleadRequest self = new ReceiptMktLifeleadRequest();
        return TeaModel.build(map, self);
    }

    public ReceiptMktLifeleadRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ReceiptMktLifeleadRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public ReceiptMktLifeleadRequest setProjectId(String projectId) {
        this.projectId = projectId;
        return this;
    }
    public String getProjectId() {
        return this.projectId;
    }

    public ReceiptMktLifeleadRequest setRegisterRequestId(String registerRequestId) {
        this.registerRequestId = registerRequestId;
        return this;
    }
    public String getRegisterRequestId() {
        return this.registerRequestId;
    }

    public ReceiptMktLifeleadRequest setLeadId(String leadId) {
        this.leadId = leadId;
        return this;
    }
    public String getLeadId() {
        return this.leadId;
    }

    public ReceiptMktLifeleadRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public ReceiptMktLifeleadRequest setOutSerialNo(String outSerialNo) {
        this.outSerialNo = outSerialNo;
        return this;
    }
    public String getOutSerialNo() {
        return this.outSerialNo;
    }

    public ReceiptMktLifeleadRequest setMessageDetail(String messageDetail) {
        this.messageDetail = messageDetail;
        return this;
    }
    public String getMessageDetail() {
        return this.messageDetail;
    }

    public ReceiptMktLifeleadRequest setExtInfo(String extInfo) {
        this.extInfo = extInfo;
        return this;
    }
    public String getExtInfo() {
        return this.extInfo;
    }

    public ReceiptMktLifeleadRequest setEncryptedUserId(String encryptedUserId) {
        this.encryptedUserId = encryptedUserId;
        return this;
    }
    public String getEncryptedUserId() {
        return this.encryptedUserId;
    }

    public ReceiptMktLifeleadRequest setEncryptedType(String encryptedType) {
        this.encryptedType = encryptedType;
        return this;
    }
    public String getEncryptedType() {
        return this.encryptedType;
    }

}
