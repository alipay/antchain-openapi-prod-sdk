// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.insurance_saas.models;

import com.aliyun.tea.*;

public class LifeLeadItem extends TeaModel {
    // 统一线索ID，批内不可重复
    /**
     * <strong>example:</strong>
     * <p>20261214xxxxxxxxxxx</p>
     */
    @NameInMap("lead_id")
    @Validation(required = true)
    public String leadId;

    // 加密后的用户标识
    /**
     * <strong>example:</strong>
     * <p>xxxx</p>
     */
    @NameInMap("encrypted_user_id")
    @Validation(required = true)
    public String encryptedUserId;

    // 外呼任务ID。蚂蚁据此映射「加V链路」
    /**
     * <strong>example:</strong>
     * <p>xxxx</p>
     */
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    // 单条扩展字段（JSON 字符串）
    /**
     * <strong>example:</strong>
     * <p>{}</p>
     */
    @NameInMap("ext_info")
    public String extInfo;

    public static LifeLeadItem build(java.util.Map<String, ?> map) throws Exception {
        LifeLeadItem self = new LifeLeadItem();
        return TeaModel.build(map, self);
    }

    public LifeLeadItem setLeadId(String leadId) {
        this.leadId = leadId;
        return this;
    }
    public String getLeadId() {
        return this.leadId;
    }

    public LifeLeadItem setEncryptedUserId(String encryptedUserId) {
        this.encryptedUserId = encryptedUserId;
        return this;
    }
    public String getEncryptedUserId() {
        return this.encryptedUserId;
    }

    public LifeLeadItem setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

    public LifeLeadItem setExtInfo(String extInfo) {
        this.extInfo = extInfo;
        return this;
    }
    public String getExtInfo() {
        return this.extInfo;
    }

}
