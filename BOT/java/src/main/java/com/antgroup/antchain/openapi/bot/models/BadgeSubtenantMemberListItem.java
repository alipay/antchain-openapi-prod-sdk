// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantMemberListItem extends TeaModel {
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

    // 外部用户 ID
    /**
     * <strong>example:</strong>
     * <p>external_001</p>
     */
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 主体 ID
    /**
     * <strong>example:</strong>
     * <p>principal_001</p>
     */
    @NameInMap("principal_id")
    @Validation(required = true)
    public String principalId;

    // 显示名称
    /**
     * <strong>example:</strong>
     * <p>用户甲</p>
     */
    @NameInMap("display_name")
    @Validation(required = true)
    public String displayName;

    // 主体全局状态
    /**
     * <strong>example:</strong>
     * <p>NORMAL</p>
     */
    @NameInMap("principal_status")
    @Validation(required = true)
    public String principalStatus;

    // 本应用工牌授权状态；未授权为 PENDING
    /**
     * <strong>example:</strong>
     * <p>PENDING</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 本应用工牌授权版本；未授权时无版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("version")
    public String version;

    // 是否创建
    /**
     * <strong>example:</strong>
     * <p>false</p>
     */
    @NameInMap("created")
    @Validation(required = true)
    public Boolean created;

    public static BadgeSubtenantMemberListItem build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantMemberListItem self = new BadgeSubtenantMemberListItem();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantMemberListItem setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public BadgeSubtenantMemberListItem setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

    public BadgeSubtenantMemberListItem setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public BadgeSubtenantMemberListItem setPrincipalId(String principalId) {
        this.principalId = principalId;
        return this;
    }
    public String getPrincipalId() {
        return this.principalId;
    }

    public BadgeSubtenantMemberListItem setDisplayName(String displayName) {
        this.displayName = displayName;
        return this;
    }
    public String getDisplayName() {
        return this.displayName;
    }

    public BadgeSubtenantMemberListItem setPrincipalStatus(String principalStatus) {
        this.principalStatus = principalStatus;
        return this;
    }
    public String getPrincipalStatus() {
        return this.principalStatus;
    }

    public BadgeSubtenantMemberListItem setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public BadgeSubtenantMemberListItem setVersion(String version) {
        this.version = version;
        return this;
    }
    public String getVersion() {
        return this.version;
    }

    public BadgeSubtenantMemberListItem setCreated(Boolean created) {
        this.created = created;
        return this;
    }
    public Boolean getCreated() {
        return this.created;
    }

}
