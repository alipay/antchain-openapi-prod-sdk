// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class QueryAntcloudMarketingagentCreativeMaterialtemplateResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // PENDING（排队中）、PROCESSING（处理中）、FAILED（处理失败）、SUBMIT_UNKNOWN（提交结果待核查，请勿重复提交）。查询时确认任务处理成功后，才存为参考素材；保存成功返回 COMPLETED 和 material_id。其他状态只返回 status。
    @NameInMap("status")
    public String status;

    // 仅当 status 为 COMPLETED 时返回。查询确认处理成功后，将模板存为参考素材（REFERENCE_STYLE）所得的素材 ID，可用于后续创作引用。按 task_id 仅保存一份，重复或并发查询均复用同一 material_id。
    @NameInMap("material_id")
    public String materialId;

    public static QueryAntcloudMarketingagentCreativeMaterialtemplateResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntcloudMarketingagentCreativeMaterialtemplateResponse self = new QueryAntcloudMarketingagentCreativeMaterialtemplateResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse setMaterialId(String materialId) {
        this.materialId = materialId;
        return this;
    }
    public String getMaterialId() {
        return this.materialId;
    }

}
