// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 自动进件订单信息
    public class LeaseOrderInfo : TeaModel {
        // 出租方平台名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>租赁宝</para>
        /// </summary>
        [NameInMap("lessor_platform_name")]
        [Validation(Required=false)]
        public string LessorPlatformName { get; set; }

        // 订单号
        /// <summary>
        /// <b>Example:</b>
        /// <para>232278957595482</para>
        /// </summary>
        [NameInMap("order_number")]
        [Validation(Required=true)]
        public string OrderNumber { get; set; }

        // 合同编号
        /// <summary>
        /// <b>Example:</b>
        /// <para>232278957595482</para>
        /// </summary>
        [NameInMap("contract_no")]
        [Validation(Required=false)]
        public string ContractNo { get; set; }

        // 合同名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>租赁合同</para>
        /// </summary>
        [NameInMap("contract_name")]
        [Validation(Required=false)]
        public string ContractName { get; set; }

        // 订单商品信息列表
        [NameInMap("order_items")]
        [Validation(Required=true)]
        public List<OrderItem> OrderItems { get; set; }

        // 设备及配件总价（单位元）
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("total_device_price")]
        [Validation(Required=true)]
        public string TotalDevicePrice { get; set; }

        // 押金金额（单位元）
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("deposit_amount")]
        [Validation(Required=false)]
        public string DepositAmount { get; set; }

        // 免押金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("free_deposit")]
        [Validation(Required=false)]
        public string FreeDeposit { get; set; }

        // 签约时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-05-31</para>
        /// </summary>
        [NameInMap("sign_time")]
        [Validation(Required=false)]
        public string SignTime { get; set; }

        // 租期起始时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-06-01</para>
        /// </summary>
        [NameInMap("lease_start_time")]
        [Validation(Required=false)]
        public string LeaseStartTime { get; set; }

        // 租期结束时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2022-06-01</para>
        /// </summary>
        [NameInMap("lease_end_time")]
        [Validation(Required=false)]
        public string LeaseEndTime { get; set; }

        // 买断金额计算公式
        /// <summary>
        /// <b>Example:</b>
        /// <para>商品官方价-已还租金-实付押金-首付款</para>
        /// </summary>
        [NameInMap("buyout_amount_formula_calc")]
        [Validation(Required=false)]
        public string BuyoutAmountFormulaCalc { get; set; }

        // 首付款（单位元）
        /// <summary>
        /// <b>Example:</b>
        /// <para>1123.00</para>
        /// </summary>
        [NameInMap("pay_in_advance")]
        [Validation(Required=false)]
        public string PayInAdvance { get; set; }

        // 创建时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2019-12-12</para>
        /// </summary>
        [NameInMap("order_create_time")]
        [Validation(Required=false)]
        public string OrderCreateTime { get; set; }

        // 到期买断价 保留两位小数 单位元
        /// <summary>
        /// <b>Example:</b>
        /// <para>23.33</para>
        /// </summary>
        [NameInMap("buy_out_price")]
        [Validation(Required=false)]
        public string BuyOutPrice { get; set; }

    }

}
