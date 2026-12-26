// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantMemberOnboardData extends TeaModel {
    // 成员操作号，不适用开户查询
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 客户租户 ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // UC 用户 ID
    /**
     * <strong>example:</strong>
     * <p>user_001</p>
     */
    @NameInMap("user_id")
    @Validation(required = true)
    public String userId;

    // IAM 外部用户 ID
    /**
     * <strong>example:</strong>
     * <p>external_001</p>
     */
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 成员主体 ID
    /**
     * <strong>example:</strong>
     * <p>principal_001</p>
     */
    @NameInMap("principal_id")
    @Validation(required = true)
    public String principalId;

    // 成员显示名称
    /**
     * <strong>example:</strong>
     * <p>示例成员</p>
     */
    @NameInMap("display_name")
    @Validation(required = true)
    public String displayName;

    // 主体全局状态
    /**
     * <strong>example:</strong>
     * <p>ACTIVE</p>
     */
    @NameInMap("principal_status")
    @Validation(required = true)
    public String principalStatus;

    // 本应用工牌授权状态，未授权为 PENDING
    /**
     * <strong>example:</strong>
     * <p>PENDING</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 本应用工牌授权版本，未授权时无版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("version")
    public String version;

    // 是否本次新建人员
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("created")
    @Validation(required = true)
    public Boolean created;

    public static BadgeSubtenantMemberOnboardData build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantMemberOnboardData self = new BadgeSubtenantMemberOnboardData();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantMemberOnboardData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeSubtenantMemberOnboardData setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public BadgeSubtenantMemberOnboardData setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

    public BadgeSubtenantMemberOnboardData setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public BadgeSubtenantMemberOnboardData setPrincipalId(String principalId) {
        this.principalId = principalId;
        return this;
    }
    public String getPrincipalId() {
        return this.principalId;
    }

    public BadgeSubtenantMemberOnboardData setDisplayName(String displayName) {
        this.displayName = displayName;
        return this;
    }
    public String getDisplayName() {
        return this.displayName;
    }

    public BadgeSubtenantMemberOnboardData setPrincipalStatus(String principalStatus) {
        this.principalStatus = principalStatus;
        return this;
    }
    public String getPrincipalStatus() {
        return this.principalStatus;
    }

    public BadgeSubtenantMemberOnboardData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public BadgeSubtenantMemberOnboardData setVersion(String version) {
        this.version = version;
        return this;
    }
    public String getVersion() {
        return this.version;
    }

    public BadgeSubtenantMemberOnboardData setCreated(Boolean created) {
        this.created = created;
        return this;
    }
    public Boolean getCreated() {
        return this.created;
    }

}
