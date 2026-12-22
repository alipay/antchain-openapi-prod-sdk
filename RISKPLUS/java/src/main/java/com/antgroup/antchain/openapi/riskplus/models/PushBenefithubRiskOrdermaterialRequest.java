// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.riskplus.models;

import com.aliyun.tea.*;

public class PushBenefithubRiskOrdermaterialRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 已授权的商品码，由蚂蚁侧提供
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 客户订单号，如 `O1001
    @NameInMap("order_no")
    @Validation(required = true)
    public String orderNo;

    // 客户生成的本次提交唯一标识，建议用 UUID
    @NameInMap("submission_id")
    @Validation(required = true)
    public String submissionId;

    // 用户姓名
    @NameInMap("user_name")
    @Validation(required = true)
    public String userName;

    // 用户证件号码，按原值填写
    @NameInMap("cert_no")
    @Validation(required = true)
    public String certNo;

    // 用户手机号，按原值填写
    @NameInMap("mobile")
    @Validation(required = true)
    public String mobile;

    // | `EMPLOYEE` 职工、`RIDER` 骑手、`NO_CLEAR_WAGE` 暂无明确工资收入
    @NameInMap("occupation_code")
    @Validation(required = true)
    public String occupationCode;

    // 本轮全量材料，按第 3 节的 JSON 数组序列化成一个表单值
    @NameInMap("material_tasks")
    @Validation(required = true)
    public String materialTasks;

    // 预留扩展字符串，如 `{}`。非空时整体更新，省略或空白时保留原值
    @NameInMap("extra")
    public String extra;

    public static PushBenefithubRiskOrdermaterialRequest build(java.util.Map<String, ?> map) throws Exception {
        PushBenefithubRiskOrdermaterialRequest self = new PushBenefithubRiskOrdermaterialRequest();
        return TeaModel.build(map, self);
    }

    public PushBenefithubRiskOrdermaterialRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushBenefithubRiskOrdermaterialRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PushBenefithubRiskOrdermaterialRequest setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public PushBenefithubRiskOrdermaterialRequest setOrderNo(String orderNo) {
        this.orderNo = orderNo;
        return this;
    }
    public String getOrderNo() {
        return this.orderNo;
    }

    public PushBenefithubRiskOrdermaterialRequest setSubmissionId(String submissionId) {
        this.submissionId = submissionId;
        return this;
    }
    public String getSubmissionId() {
        return this.submissionId;
    }

    public PushBenefithubRiskOrdermaterialRequest setUserName(String userName) {
        this.userName = userName;
        return this;
    }
    public String getUserName() {
        return this.userName;
    }

    public PushBenefithubRiskOrdermaterialRequest setCertNo(String certNo) {
        this.certNo = certNo;
        return this;
    }
    public String getCertNo() {
        return this.certNo;
    }

    public PushBenefithubRiskOrdermaterialRequest setMobile(String mobile) {
        this.mobile = mobile;
        return this;
    }
    public String getMobile() {
        return this.mobile;
    }

    public PushBenefithubRiskOrdermaterialRequest setOccupationCode(String occupationCode) {
        this.occupationCode = occupationCode;
        return this;
    }
    public String getOccupationCode() {
        return this.occupationCode;
    }

    public PushBenefithubRiskOrdermaterialRequest setMaterialTasks(String materialTasks) {
        this.materialTasks = materialTasks;
        return this;
    }
    public String getMaterialTasks() {
        return this.materialTasks;
    }

    public PushBenefithubRiskOrdermaterialRequest setExtra(String extra) {
        this.extra = extra;
        return this;
    }
    public String getExtra() {
        return this.extra;
    }

}
