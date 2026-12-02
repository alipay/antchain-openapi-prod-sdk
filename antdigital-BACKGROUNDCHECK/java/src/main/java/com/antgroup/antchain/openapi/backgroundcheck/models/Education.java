// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.backgroundcheck.models;

import com.aliyun.tea.*;

public class Education extends TeaModel {
    // 学历编码
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("certificate_no")
    @Validation(required = true)
    public String certificateNo;

    // 学校名称
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("school_name")
    @Validation(required = true)
    public String schoolName;

    // 专业
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("major")
    @Validation(required = true)
    public String major;

    // 学历等级
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("degree")
    @Validation(required = true)
    public String degree;

    // 学习形式
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("study_form")
    @Validation(required = true)
    public String studyForm;

    // 开始时间
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("start_date")
    @Validation(required = true)
    public String startDate;

    // 结束时间
    /**
     * <strong>example:</strong>
     * <p>无</p>
     */
    @NameInMap("end_date")
    @Validation(required = true)
    public String endDate;

    public static Education build(java.util.Map<String, ?> map) throws Exception {
        Education self = new Education();
        return TeaModel.build(map, self);
    }

    public Education setCertificateNo(String certificateNo) {
        this.certificateNo = certificateNo;
        return this;
    }
    public String getCertificateNo() {
        return this.certificateNo;
    }

    public Education setSchoolName(String schoolName) {
        this.schoolName = schoolName;
        return this;
    }
    public String getSchoolName() {
        return this.schoolName;
    }

    public Education setMajor(String major) {
        this.major = major;
        return this;
    }
    public String getMajor() {
        return this.major;
    }

    public Education setDegree(String degree) {
        this.degree = degree;
        return this;
    }
    public String getDegree() {
        return this.degree;
    }

    public Education setStudyForm(String studyForm) {
        this.studyForm = studyForm;
        return this;
    }
    public String getStudyForm() {
        return this.studyForm;
    }

    public Education setStartDate(String startDate) {
        this.startDate = startDate;
        return this;
    }
    public String getStartDate() {
        return this.startDate;
    }

    public Education setEndDate(String endDate) {
        this.endDate = endDate;
        return this;
    }
    public String getEndDate() {
        return this.endDate;
    }

}
