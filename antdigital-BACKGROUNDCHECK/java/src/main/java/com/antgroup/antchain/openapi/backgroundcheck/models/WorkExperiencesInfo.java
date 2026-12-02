// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.backgroundcheck.models;

import com.aliyun.tea.*;

public class WorkExperiencesInfo extends TeaModel {
    // 工作开始日期
    /**
     * <strong>example:</strong>
     * <p>12</p>
     */
    @NameInMap("work_start_time")
    @Validation(maximum = 32)
    public Long workStartTime;

    // 工作结束日期
    /**
     * <strong>example:</strong>
     * <p>12</p>
     */
    @NameInMap("work_end_time")
    @Validation(maximum = 32)
    public Long workEndTime;

    // 公司名称
    /**
     * <strong>example:</strong>
     * <p>xxx有限公司</p>
     */
    @NameInMap("company_name")
    @Validation(maxLength = 128)
    public String companyName;

    // 工作描述
    /**
     * <strong>example:</strong>
     * <p>工作描述</p>
     */
    @NameInMap("work_desc")
    @Validation(maxLength = 1024)
    public String workDesc;

    // 职业
    /**
     * <strong>example:</strong>
     * <p>职业</p>
     */
    @NameInMap("job_name")
    @Validation(maxLength = 128)
    public String jobName;

    // 行业名称
    /**
     * <strong>example:</strong>
     * <p>行业名称</p>
     */
    @NameInMap("profession_name")
    @Validation(maxLength = 128)
    public String professionName;

    public static WorkExperiencesInfo build(java.util.Map<String, ?> map) throws Exception {
        WorkExperiencesInfo self = new WorkExperiencesInfo();
        return TeaModel.build(map, self);
    }

    public WorkExperiencesInfo setWorkStartTime(Long workStartTime) {
        this.workStartTime = workStartTime;
        return this;
    }
    public Long getWorkStartTime() {
        return this.workStartTime;
    }

    public WorkExperiencesInfo setWorkEndTime(Long workEndTime) {
        this.workEndTime = workEndTime;
        return this;
    }
    public Long getWorkEndTime() {
        return this.workEndTime;
    }

    public WorkExperiencesInfo setCompanyName(String companyName) {
        this.companyName = companyName;
        return this;
    }
    public String getCompanyName() {
        return this.companyName;
    }

    public WorkExperiencesInfo setWorkDesc(String workDesc) {
        this.workDesc = workDesc;
        return this;
    }
    public String getWorkDesc() {
        return this.workDesc;
    }

    public WorkExperiencesInfo setJobName(String jobName) {
        this.jobName = jobName;
        return this;
    }
    public String getJobName() {
        return this.jobName;
    }

    public WorkExperiencesInfo setProfessionName(String professionName) {
        this.professionName = professionName;
        return this;
    }
    public String getProfessionName() {
        return this.professionName;
    }

}
