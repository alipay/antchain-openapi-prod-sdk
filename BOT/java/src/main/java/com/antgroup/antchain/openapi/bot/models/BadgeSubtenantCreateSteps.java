// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantCreateSteps extends TeaModel {
    // 租户步骤结果（示例为占位值）
    /**
     * <strong>example:</strong>
     * <p>STEP_RESULT</p>
     */
    @NameInMap("tenant")
    public String tenant;

    // 初始管理员步骤结果（示例为占位值）
    /**
     * <strong>example:</strong>
     * <p>STEP_RESULT</p>
     */
    @NameInMap("initial_admin")
    public String initialAdmin;

    // 投影步骤结果
    /**
     * <strong>example:</strong>
     * <p>STEP_RESULT</p>
     */
    @NameInMap("projection")
    public String projection;

    // 业务步骤结果
    /**
     * <strong>example:</strong>
     * <p>STEP_RESULT</p>
     */
    @NameInMap("business")
    public String business;

    // 关系步骤结果
    /**
     * <strong>example:</strong>
     * <p>STEP_RESULT</p>
     */
    @NameInMap("relation")
    public String relation;

    // 应用开通步骤结果；可包含 iot_center 字符串。
    /**
     * <strong>example:</strong>
     * <p>{&quot;iot_center&quot;:&quot;ENABLED&quot;}</p>
     */
    @NameInMap("applications")
    public BadgeSubtenantApplications applications;

    public static BadgeSubtenantCreateSteps build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantCreateSteps self = new BadgeSubtenantCreateSteps();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantCreateSteps setTenant(String tenant) {
        this.tenant = tenant;
        return this;
    }
    public String getTenant() {
        return this.tenant;
    }

    public BadgeSubtenantCreateSteps setInitialAdmin(String initialAdmin) {
        this.initialAdmin = initialAdmin;
        return this;
    }
    public String getInitialAdmin() {
        return this.initialAdmin;
    }

    public BadgeSubtenantCreateSteps setProjection(String projection) {
        this.projection = projection;
        return this;
    }
    public String getProjection() {
        return this.projection;
    }

    public BadgeSubtenantCreateSteps setBusiness(String business) {
        this.business = business;
        return this;
    }
    public String getBusiness() {
        return this.business;
    }

    public BadgeSubtenantCreateSteps setRelation(String relation) {
        this.relation = relation;
        return this;
    }
    public String getRelation() {
        return this.relation;
    }

    public BadgeSubtenantCreateSteps setApplications(BadgeSubtenantApplications applications) {
        this.applications = applications;
        return this;
    }
    public BadgeSubtenantApplications getApplications() {
        return this.applications;
    }

}
