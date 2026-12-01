// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.energytool.models;

import com.aliyun.tea.*;

public class QueryElectricDatacontentResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 查询是否成功，Y成功，N失败
    @NameInMap("success_flag")
    public String successFlag;

    // 失败时返回，0无权限，1无数据，2参数错误，3内容不存在，9999系统异常
    @NameInMap("error_code")
    public String errorCode;

    // 失败时返回错误描述
    @NameInMap("error_msg")
    public String errorMsg;

    // 回显请求的数据内容ID
    @NameInMap("content_id")
    public String contentId;

    // 回显请求的市场编码
    @NameInMap("market_code")
    public String marketCode;

    // 成功时返回，满足查询条件的总条数
    @NameInMap("total_count")
    public Long totalCount;

    // 成功时返回，本页数据条数
    @NameInMap("data_count")
    public Long dataCount;

    // 成功时返回，实际页码，最新模式固定为1
    @NameInMap("page_no")
    public Long pageNo;

    // 成功时返回，实际每页条数，最新模式固定为1
    @NameInMap("page_size")
    public Long pageSize;

    // 成功时返回，数据明细的JSON数组字符串
    @NameInMap("data_json")
    public String dataJson;

    public static QueryElectricDatacontentResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryElectricDatacontentResponse self = new QueryElectricDatacontentResponse();
        return TeaModel.build(map, self);
    }

    public QueryElectricDatacontentResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryElectricDatacontentResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryElectricDatacontentResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryElectricDatacontentResponse setSuccessFlag(String successFlag) {
        this.successFlag = successFlag;
        return this;
    }
    public String getSuccessFlag() {
        return this.successFlag;
    }

    public QueryElectricDatacontentResponse setErrorCode(String errorCode) {
        this.errorCode = errorCode;
        return this;
    }
    public String getErrorCode() {
        return this.errorCode;
    }

    public QueryElectricDatacontentResponse setErrorMsg(String errorMsg) {
        this.errorMsg = errorMsg;
        return this;
    }
    public String getErrorMsg() {
        return this.errorMsg;
    }

    public QueryElectricDatacontentResponse setContentId(String contentId) {
        this.contentId = contentId;
        return this;
    }
    public String getContentId() {
        return this.contentId;
    }

    public QueryElectricDatacontentResponse setMarketCode(String marketCode) {
        this.marketCode = marketCode;
        return this;
    }
    public String getMarketCode() {
        return this.marketCode;
    }

    public QueryElectricDatacontentResponse setTotalCount(Long totalCount) {
        this.totalCount = totalCount;
        return this;
    }
    public Long getTotalCount() {
        return this.totalCount;
    }

    public QueryElectricDatacontentResponse setDataCount(Long dataCount) {
        this.dataCount = dataCount;
        return this;
    }
    public Long getDataCount() {
        return this.dataCount;
    }

    public QueryElectricDatacontentResponse setPageNo(Long pageNo) {
        this.pageNo = pageNo;
        return this;
    }
    public Long getPageNo() {
        return this.pageNo;
    }

    public QueryElectricDatacontentResponse setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

    public QueryElectricDatacontentResponse setDataJson(String dataJson) {
        this.dataJson = dataJson;
        return this;
    }
    public String getDataJson() {
        return this.dataJson;
    }

}
