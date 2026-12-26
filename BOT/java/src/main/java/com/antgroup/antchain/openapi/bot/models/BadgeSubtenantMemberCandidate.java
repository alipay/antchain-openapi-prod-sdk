// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantMemberCandidate extends TeaModel {
    // 候选成员所属租户 ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // 候选成员外部用户 ID
    /**
     * <strong>example:</strong>
     * <p>user_001</p>
     */
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 候选成员显示名称
    /**
     * <strong>example:</strong>
     * <p>示例成员</p>
     */
    @NameInMap("display_name")
    @Validation(required = true)
    public String displayName;

    public static BadgeSubtenantMemberCandidate build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantMemberCandidate self = new BadgeSubtenantMemberCandidate();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantMemberCandidate setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public BadgeSubtenantMemberCandidate setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public BadgeSubtenantMemberCandidate setDisplayName(String displayName) {
        this.displayName = displayName;
        return this;
    }
    public String getDisplayName() {
        return this.displayName;
    }

}
