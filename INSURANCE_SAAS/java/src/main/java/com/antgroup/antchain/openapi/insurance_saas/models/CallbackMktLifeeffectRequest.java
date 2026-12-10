// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.insurance_saas.models;

import com.aliyun.tea.*;

public class CallbackMktLifeeffectRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 请求id，每一次请求保持唯一；若重复，则更新原数据
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 项目ID，待蚂蚁分配
    @NameInMap("project_id")
    @Validation(required = true)
    public String projectId;

    // 投保特征短链，挂短模式必填
    @NameInMap("insure_short_url")
    public String insureShortUrl;

    // 加密类型：MD5，32位[小]
    @NameInMap("encryption_type")
    public String encryptionType;

    // 加密用户标识，lead_id为空时必填
    @NameInMap("encrypted_user_id")
    public String encryptedUserId;

    // 用以识别当前用户点击投保页面的唯一标识
    @NameInMap("landing_visit_id")
    @Validation(required = true)
    public String landingVisitId;

    // 事件类型（节点类：LIVE_STREAMING_START/LIVE_STREAMING_END/FORM_SUBMIT/POLICY_ISSUE/PREMIUM_PAYMENT/UNDERWRITING/WECHAT_ADDED/FIRST_TOUCH/PLAN_DELIVERED；标签类：LABEL_SMS_SEND/LABEL_ADD/LABEL_RENEWAL_M2/LABEL_RENEWAL_M3/LABEL_INTENTION）
    @NameInMap("node_type")
    @Validation(required = true)
    public String nodeType;

    // 事件状态，节点类：0-未完成 1-已完成；标签类：支持1-X格式（X为标签值）
    @NameInMap("node_status")
    @Validation(required = true)
    public String nodeStatus;

    // 事件完成时间（yyyy-MM-dd HH:mm:ss）
    @NameInMap("event_time")
    @Validation(required = true)
    public String eventTime;

    // 扩展json字段，最大2048字符，用于传递isfrommy数据源、年化保费等扩展信息
    @NameInMap("ext_info")
    public String extInfo;

    // 统一线索ID，encrypted_user_id为空时必填
    @NameInMap("lead_id")
    public String leadId;

    // 加V链路，可选类型：LANDING_PAGE_ADD、WECHAT_LINK_ADD、SMS_VERIFY_CODE_ADD、SEAT_DIRECT_ADD
    @NameInMap("lead_type")
    public String leadType;

    public static CallbackMktLifeeffectRequest build(java.util.Map<String, ?> map) throws Exception {
        CallbackMktLifeeffectRequest self = new CallbackMktLifeeffectRequest();
        return TeaModel.build(map, self);
    }

    public CallbackMktLifeeffectRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CallbackMktLifeeffectRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public CallbackMktLifeeffectRequest setProjectId(String projectId) {
        this.projectId = projectId;
        return this;
    }
    public String getProjectId() {
        return this.projectId;
    }

    public CallbackMktLifeeffectRequest setInsureShortUrl(String insureShortUrl) {
        this.insureShortUrl = insureShortUrl;
        return this;
    }
    public String getInsureShortUrl() {
        return this.insureShortUrl;
    }

    public CallbackMktLifeeffectRequest setEncryptionType(String encryptionType) {
        this.encryptionType = encryptionType;
        return this;
    }
    public String getEncryptionType() {
        return this.encryptionType;
    }

    public CallbackMktLifeeffectRequest setEncryptedUserId(String encryptedUserId) {
        this.encryptedUserId = encryptedUserId;
        return this;
    }
    public String getEncryptedUserId() {
        return this.encryptedUserId;
    }

    public CallbackMktLifeeffectRequest setLandingVisitId(String landingVisitId) {
        this.landingVisitId = landingVisitId;
        return this;
    }
    public String getLandingVisitId() {
        return this.landingVisitId;
    }

    public CallbackMktLifeeffectRequest setNodeType(String nodeType) {
        this.nodeType = nodeType;
        return this;
    }
    public String getNodeType() {
        return this.nodeType;
    }

    public CallbackMktLifeeffectRequest setNodeStatus(String nodeStatus) {
        this.nodeStatus = nodeStatus;
        return this;
    }
    public String getNodeStatus() {
        return this.nodeStatus;
    }

    public CallbackMktLifeeffectRequest setEventTime(String eventTime) {
        this.eventTime = eventTime;
        return this;
    }
    public String getEventTime() {
        return this.eventTime;
    }

    public CallbackMktLifeeffectRequest setExtInfo(String extInfo) {
        this.extInfo = extInfo;
        return this;
    }
    public String getExtInfo() {
        return this.extInfo;
    }

    public CallbackMktLifeeffectRequest setLeadId(String leadId) {
        this.leadId = leadId;
        return this;
    }
    public String getLeadId() {
        return this.leadId;
    }

    public CallbackMktLifeeffectRequest setLeadType(String leadType) {
        this.leadType = leadType;
        return this;
    }
    public String getLeadType() {
        return this.leadType;
    }

}
