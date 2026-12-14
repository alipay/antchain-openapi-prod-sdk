// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.insurance_saas.models;

import com.aliyun.tea.*;

public class NotifyMktLifeleadRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 请求id
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 保险营销项目ID，由蚂蚁提供
    @NameInMap("project_id")
    @Validation(required = true)
    public String projectId;

    // 加密类型：MD5 / SHA256 / MOBILE，整批一致
    @NameInMap("encryption_type")
    @Validation(required = true)
    public String encryptionType;

    // 线索明细
    @NameInMap("lead_list")
    @Validation(required = true)
    public java.util.List<LifeLeadItem> leadList;

    // 批次级扩展字段
    @NameInMap("ext_info")
    public String extInfo;

    public static NotifyMktLifeleadRequest build(java.util.Map<String, ?> map) throws Exception {
        NotifyMktLifeleadRequest self = new NotifyMktLifeleadRequest();
        return TeaModel.build(map, self);
    }

    public NotifyMktLifeleadRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public NotifyMktLifeleadRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public NotifyMktLifeleadRequest setProjectId(String projectId) {
        this.projectId = projectId;
        return this;
    }
    public String getProjectId() {
        return this.projectId;
    }

    public NotifyMktLifeleadRequest setEncryptionType(String encryptionType) {
        this.encryptionType = encryptionType;
        return this;
    }
    public String getEncryptionType() {
        return this.encryptionType;
    }

    public NotifyMktLifeleadRequest setLeadList(java.util.List<LifeLeadItem> leadList) {
        this.leadList = leadList;
        return this;
    }
    public java.util.List<LifeLeadItem> getLeadList() {
        return this.leadList;
    }

    public NotifyMktLifeleadRequest setExtInfo(String extInfo) {
        this.extInfo = extInfo;
        return this;
    }
    public String getExtInfo() {
        return this.extInfo;
    }

}
