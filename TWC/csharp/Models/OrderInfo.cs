// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 订单信息
    public class OrderInfo : TeaModel {
        // 出租方平台名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>租赁宝</para>
        /// </summary>
        [NameInMap("lessor_platform_name")]
        [Validation(Required=true)]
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
        [Validation(Required=true)]
        public string ContractNo { get; set; }

        // 合同名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>租赁宝合同</para>
        /// </summary>
        [NameInMap("contract_name")]
        [Validation(Required=true)]
        public string ContractName { get; set; }

        // 订单商品信息
        [NameInMap("order_items")]
        [Validation(Required=true)]
        public List<OrderItem> OrderItems { get; set; }

        // 设备及配件总价
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("total_device_price")]
        [Validation(Required=true)]
        public string TotalDevicePrice { get; set; }

        // 押金金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("deposit_amount")]
        [Validation(Required=true)]
        public string DepositAmount { get; set; }

        // 免押金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>1123.00</para>
        /// </summary>
        [NameInMap("free_deposit")]
        [Validation(Required=true)]
        public string FreeDeposit { get; set; }

        // 签约时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-05-07 17:13:50</para>
        /// </summary>
        [NameInMap("signing_time")]
        [Validation(Required=true)]
        public string SigningTime { get; set; }

        // 租期起始时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-05-07 17:13:50</para>
        /// </summary>
        [NameInMap("lease_start_time")]
        [Validation(Required=true)]
        public string LeaseStartTime { get; set; }

        // 租期结束时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2021-05-07 17:13:50</para>
        /// </summary>
        [NameInMap("lease_end_time")]
        [Validation(Required=true)]
        public string LeaseEndTime { get; set; }

        // 买断金额计算公式
        /// <summary>
        /// <b>Example:</b>
        /// <para>到期转售买断款+未还租金-实付押金</para>
        /// </summary>
        [NameInMap("buyout_amount_formula_calc")]
        [Validation(Required=true)]
        public string BuyoutAmountFormulaCalc { get; set; }

        // 首付款
        /// <summary>
        /// <b>Example:</b>
        /// <para>123.00</para>
        /// </summary>
        [NameInMap("pay_in_advance")]
        [Validation(Required=true)]
        public string PayInAdvance { get; set; }

    }

}
