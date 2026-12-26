// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantListItem extends TeaModel {
    // 客户租户 ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // 父租户 ID
    /**
     * <strong>example:</strong>
     * <p>root_001</p>
     */
    @NameInMap("parent_tenant_id")
    @Validation(required = true)
    public String parentTenantId;

    // 客户租户名称
    /**
     * <strong>example:</strong>
     * <p>示例客户</p>
     */
    @NameInMap("tenant_name")
    @Validation(required = true)
    public String tenantName;

    // 客户状态
    /**
     * <strong>example:</strong>
     * <p>ACTIVE</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 实时是否可接收设备
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("can_receive_devices")
    @Validation(required = true)
    public Boolean canReceiveDevices;

    public static BadgeSubtenantListItem build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantListItem self = new BadgeSubtenantListItem();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantListItem setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public BadgeSubtenantListItem setParentTenantId(String parentTenantId) {
        this.parentTenantId = parentTenantId;
        return this;
    }
    public String getParentTenantId() {
        return this.parentTenantId;
    }

    public BadgeSubtenantListItem setTenantName(String tenantName) {
        this.tenantName = tenantName;
        return this;
    }
    public String getTenantName() {
        return this.tenantName;
    }

    public BadgeSubtenantListItem setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public BadgeSubtenantListItem setCanReceiveDevices(Boolean canReceiveDevices) {
        this.canReceiveDevices = canReceiveDevices;
        return this;
    }
    public Boolean getCanReceiveDevices() {
        return this.canReceiveDevices;
    }

}
